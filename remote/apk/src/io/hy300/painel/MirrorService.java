package io.hy300.painel;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.Service;
import android.content.Intent;
import android.graphics.Color;
import android.graphics.PixelFormat;
import android.media.AudioAttributes;
import android.media.AudioFormat;
import android.media.AudioTrack;
import android.media.MediaCodec;
import android.media.MediaFormat;
import android.os.Build;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.provider.Settings;
import android.util.Log;
import android.view.Gravity;
import android.view.KeyEvent;
import android.view.Surface;
import android.view.SurfaceHolder;
import android.view.SurfaceView;
import android.view.WindowManager;
import android.widget.FrameLayout;
import android.widget.TextView;

import java.io.DataInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.InetSocketAddress;
import java.net.ServerSocket;
import java.net.Socket;
import java.nio.ByteBuffer;
import java.nio.charset.StandardCharsets;
import java.util.concurrent.ArrayBlockingQueue;

/**
 * Receptor do espelho do celular (app io.exorcist.beam). Aberto pelo agente com
 * `am start-foreground-service --es key K` depois que o celular apresentou um ticket valido.
 *
 * Sobreposicao (TYPE_APPLICATION_OVERLAY), nao activity: o firmware mata o app da frente quando outra
 * activity assume a tela; assim, ao parar, o app que estava na frente reaparece sozinho.
 * Ouve uma unica conexao TCP na porta 8302 (20 s para chegar), decodifica H.264 e AAC por hardware
 * (MediaCodec) e para por completo quando o celular desconecta. Nada fica rodando sem espelho.
 *
 * So aceita o endereco que o agente passou em --es from (o celular do ticket). Protocolo cifrado: Seal.java
 * (BEAM2). O antigo, usado pelo proprio agente em 127.0.0.1 e por apps de celular sem atualizar (big-endian):
 * linha "BEAM1 <chave>\n" -> "OK\n"; depois pacotes
 * [tipo u8][flags u8][tamanho u32][pts_us i64][dados]. Tipos: 1 config de video (SPS+PPS Annex B),
 * 2 quadro de video, 3 config de audio (AudioSpecificConfig, 48 kHz estereo), 4 quadro AAC, 5 aviso (texto UTF-8; vazio apaga), 6 sinal de vida (ignorado).
 */
public class MirrorService extends Service {
    static final int PORT = 8302;
    private static final String TAG = "BeamMirror";
    private final Handler ui = new Handler(Looper.getMainLooper());
    private WindowManager wm;
    private FrameLayout root;
    private SurfaceView surf;
    private TextView label;
    private volatile Surface surface;
    private volatile Thread net;
    private volatile ServerSocket server;
    private volatile Socket sock;
    private volatile String key, from;
    private Seal seal; // so na thread de rede; null = BEAM1
    private String who = "";

    @Override public IBinder onBind(Intent i) { return null; }

    @Override public int onStartCommand(Intent in, int flags, int startId) {
        foreground();
        String k = in == null ? null : in.getStringExtra("key");
        if (k == null || k.length() < 16) { if (net == null) stopSelf(); return START_NOT_STICKY; }
        if (Build.VERSION.SDK_INT >= 23 && !Settings.canDrawOverlays(this)) { Log.w(TAG, "sem permissao de sobreposicao"); stopSelf(); return START_NOT_STICKY; }
        who = in.getStringExtra("who") == null ? "" : in.getStringExtra("who");
        closeNet(); // um novo celular assume
        key = k;
        from = in.getStringExtra("from");
        showWindow();
        Thread t = new Thread(this::serve, "beam-mirror");
        net = t;
        t.start();
        return START_NOT_STICKY;
    }

    private void foreground() {
        if (Build.VERSION.SDK_INT < 26) return;
        NotificationManager nm = getSystemService(NotificationManager.class);
        nm.createNotificationChannel(new NotificationChannel("mirror", "Espelho do celular", NotificationManager.IMPORTANCE_MIN));
        startForeground(3, new Notification.Builder(this, "mirror").setSmallIcon(android.R.drawable.ic_menu_slideshow)
                .setContentTitle("The Exorcist Beam").setContentText("Espelhando o celular").build());
    }

    private void showWindow() {
        if (root != null) { setLabel("Conectando ao celular" + (who.isEmpty() ? "" : " de " + who) + "…"); return; }
        wm = (WindowManager) getSystemService(WINDOW_SERVICE);
        root = new FrameLayout(this) {
            @Override public boolean dispatchKeyEvent(KeyEvent e) {
                if (e.getKeyCode() == KeyEvent.KEYCODE_BACK) { if (e.getAction() == KeyEvent.ACTION_UP) stopAll(); return true; }
                return super.dispatchKeyEvent(e);
            }
        };
        root.setBackgroundColor(Color.BLACK);
        surf = new SurfaceView(this);
        surf.getHolder().addCallback(new SurfaceHolder.Callback() {
            @Override public void surfaceCreated(SurfaceHolder h) { surface = h.getSurface(); }
            @Override public void surfaceChanged(SurfaceHolder h, int f, int w, int hh) { }
            @Override public void surfaceDestroyed(SurfaceHolder h) { surface = null; }
        });
        root.addView(surf, new FrameLayout.LayoutParams(-1, -1, Gravity.CENTER));
        label = new TextView(this);
        label.setTextColor(Color.WHITE);
        label.setTextSize(22);
        label.setGravity(Gravity.CENTER);
        label.setPadding(40, 40, 40, 40);
        label.setText("Conectando ao celular" + (who.isEmpty() ? "" : " de " + who) + "…");
        root.addView(label, new FrameLayout.LayoutParams(-1, -2, Gravity.BOTTOM));
        WindowManager.LayoutParams lp = new WindowManager.LayoutParams(-1, -1,
                Build.VERSION.SDK_INT >= 26 ? WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY : WindowManager.LayoutParams.TYPE_PHONE,
                WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON | WindowManager.LayoutParams.FLAG_LAYOUT_IN_SCREEN | WindowManager.LayoutParams.FLAG_FULLSCREEN,
                PixelFormat.OPAQUE);
        try { wm.addView(root, lp); root.requestFocus(); } catch (RuntimeException e) { Log.w(TAG, "overlay", e); root = null; stopSelf(); }
    }

    private void setLabel(final String s) {
        ui.post(() -> { if (label != null) { label.setText(s == null ? "" : s); label.setVisibility(s == null || s.isEmpty() ? android.view.View.GONE : android.view.View.VISIBLE); } });
    }

    /** Ajusta a SurfaceView a proporcao do video (sem esticar). */
    private void fit(final int vw, final int vh) {
        ui.post(() -> {
            if (root == null || vw <= 0 || vh <= 0) return;
            int W = root.getWidth(), H = root.getHeight();
            if (W <= 0 || H <= 0) return;
            int w = W, h = (int) ((long) W * vh / vw);
            if (h > H) { h = H; w = (int) ((long) H * vw / vh); }
            surf.setLayoutParams(new FrameLayout.LayoutParams(w, h, Gravity.CENTER));
        });
    }

    private void serve() {
        Thread me = Thread.currentThread();
        MediaCodec vdec = null;
        AudioOut aout = null;
        try {
            ServerSocket ss = new ServerSocket();
            ss.setReuseAddress(true);
            ss.bind(new InetSocketAddress(PORT), 8);
            ss.setSoTimeout(20000);
            server = ss;
            Socket s;
            while (true) {
                s = ss.accept();
                s.setSoTimeout(3000);
                if (allowed(s) && checkKey(s)) break;
                try { s.close(); } catch (IOException ignored) { }
            }
            ss.close();
            server = null;
            sock = s;
            s.setTcpNoDelay(true);
            s.setReceiveBufferSize(512 * 1024);
            s.setSoTimeout(15000); // o celular manda keepalive (aviso vazio) quando a tela nao muda
            setLabel("");
            DataInputStream in = new DataInputStream(s.getInputStream());
            byte[] buf = new byte[256 * 1024];
            byte[] csd = null;
            Seal sl = seal;
            while (net == me) {
                int type, len;
                long pts;
                if (sl != null) {
                    ByteBuffer p = sl.read(in);
                    type = p.get();
                    p.get(); // flags
                    pts = p.getLong();
                    len = p.remaining();
                    if (len > buf.length) buf = new byte[len];
                    p.get(buf, 0, len);
                } else {
                    type = in.readUnsignedByte();
                    in.readUnsignedByte(); // flags
                    len = in.readInt();
                    pts = in.readLong();
                    if (len < 0 || len > 4 * 1024 * 1024) throw new IOException("pacote invalido");
                    if (len > buf.length) buf = new byte[len];
                    in.readFully(buf, 0, len);
                }
                switch (type) {
                    case 1: { // config de video: (re)cria o decoder (rotacao muda a resolucao)
                        csd = java.util.Arrays.copyOf(buf, len);
                        if (vdec != null) { stopCodec(vdec); vdec = null; }
                        vdec = videoDecoder(csd);
                        break;
                    }
                    case 2:
                        if (vdec != null) feed(vdec, buf, len, pts);
                        break;
                    case 3:
                        if (aout != null) aout.close();
                        aout = new AudioOut(java.util.Arrays.copyOf(buf, len));
                        break;
                    case 4:
                        if (aout != null) aout.offer(java.util.Arrays.copyOf(buf, len), pts);
                        break;
                    case 5:
                        if (len > 0) setLabel(new String(buf, 0, len, StandardCharsets.UTF_8).trim());
                        break;
                    default:
                        break;
                }
            }
        } catch (IOException | RuntimeException e) {
            Log.i(TAG, "fim do espelho: " + e);
        } finally {
            if (vdec != null) stopCodec(vdec);
            if (aout != null) aout.close();
            if (net == me) ui.post(this::stopAll);
        }
    }

    /** Outro aparelho da rede nao ocupa o receptor. Sem --es from (agente antigo) vale so a chave. */
    private boolean allowed(Socket s) {
        String f = from;
        if (f == null || f.isEmpty()) return true;
        try { return java.net.InetAddress.getByName(f).equals(s.getInetAddress()); } // IP literal: sem DNS
        catch (IOException e) { return false; }
    }

    private boolean checkKey(Socket s) {
        seal = null;
        try {
            InputStream in = s.getInputStream();
            StringBuilder sb = new StringBuilder();
            for (int c; (c = in.read()) != -1 && c != '\n' && sb.length() < 160; ) sb.append((char) c);
            String[] h = sb.toString().trim().split(" ");
            if (h.length == 3 && "BEAM2".equals(h[0])) {
                String k = key, nc = h[1], ns = Seal.nonce();
                if (!Seal.same(h[2], Seal.proof(k, "celular", nc))) return false;
                Seal sl = new Seal(k, nc, ns);
                s.getOutputStream().write(("OK " + ns + " " + Seal.proof(k, "projetor", nc + " " + ns) + "\n").getBytes(StandardCharsets.US_ASCII));
                seal = sl;
                return true;
            }
            String want = "BEAM1 " + key;
            if (!constEq(sb.toString().trim(), want)) return false;
            OutputStream o = s.getOutputStream();
            o.write("OK\n".getBytes(StandardCharsets.US_ASCII));
            o.flush();
            return true;
        } catch (IOException | java.security.GeneralSecurityException e) { return false; }
    }

    private static boolean constEq(String a, String b) {
        if (a.length() != b.length()) return false;
        int r = 0;
        for (int i = 0; i < a.length(); i++) r |= a.charAt(i) ^ b.charAt(i);
        return r == 0;
    }

    private MediaCodec videoDecoder(byte[] csd) throws IOException {
        for (int i = 0; i < 50 && surface == null; i++) { try { Thread.sleep(20); } catch (InterruptedException ignored) { } }
        if (surface == null) throw new IOException("sem superficie");
        MediaFormat f = MediaFormat.createVideoFormat(MediaFormat.MIMETYPE_VIDEO_AVC, 1280, 720);
        f.setByteBuffer("csd-0", ByteBuffer.wrap(csd));
        MediaCodec t = MediaCodec.createDecoderByType(MediaFormat.MIMETYPE_VIDEO_AVC);
        if (Build.VERSION.SDK_INT >= 30) {
            f.setInteger(MediaFormat.KEY_LOW_LATENCY, 1);
            try { t.configure(f, surface, null, 0); }
            catch (RuntimeException e) { // o decoder da Rockchip recusa low-latency (-1010): refaz sem
                t.release();
                f.removeKey(MediaFormat.KEY_LOW_LATENCY);
                t = MediaCodec.createDecoderByType(MediaFormat.MIMETYPE_VIDEO_AVC);
                t.configure(f, surface, null, 0);
            }
        } else t.configure(f, surface, null, 0);
        final MediaCodec c = t;
        c.start();
        Thread drain = new Thread(() -> {
            MediaCodec.BufferInfo bi = new MediaCodec.BufferInfo();
            try {
                while (true) {
                    int o = c.dequeueOutputBuffer(bi, 100000);
                    if (o >= 0) {
                        c.releaseOutputBuffer(o, true); // mostra ja: menor latencia
                        if ((bi.flags & MediaCodec.BUFFER_FLAG_END_OF_STREAM) != 0) break;
                    } else if (o == MediaCodec.INFO_OUTPUT_FORMAT_CHANGED) {
                        MediaFormat of = c.getOutputFormat();
                        int w = of.getInteger(MediaFormat.KEY_WIDTH), h = of.getInteger(MediaFormat.KEY_HEIGHT);
                        if (of.containsKey("crop-right")) { w = of.getInteger("crop-right") - of.getInteger("crop-left") + 1; h = of.getInteger("crop-bottom") - of.getInteger("crop-top") + 1; }
                        fit(w, h);
                    }
                }
            } catch (RuntimeException ignored) { } // codec parado
        }, "beam-vdrain");
        drain.start();
        return c;
    }

    private static void feed(MediaCodec c, byte[] b, int len, long pts) {
        try {
            int i = c.dequeueInputBuffer(50000);
            if (i < 0) return; // decoder atrasado: descarta (o emissor manda quadro-chave periodico)
            ByteBuffer bb = c.getInputBuffer(i);
            bb.clear();
            bb.put(b, 0, len);
            c.queueInputBuffer(i, 0, len, pts, 0);
        } catch (RuntimeException ignored) { }
    }

    private static void stopCodec(MediaCodec c) {
        try { c.stop(); } catch (RuntimeException ignored) { }
        try { c.release(); } catch (RuntimeException ignored) { }
    }

    /** AAC -> PCM -> AudioTrack, numa thread propria (a escrita no AudioTrack bloqueia). */
    private static final class AudioOut implements Runnable {
        private final ArrayBlockingQueue<Object[]> q = new ArrayBlockingQueue<>(64);
        private final MediaCodec dec;
        private final AudioTrack track;
        private volatile boolean run = true;
        private final Thread t;

        AudioOut(byte[] asc) throws IOException {
            MediaFormat f = MediaFormat.createAudioFormat(MediaFormat.MIMETYPE_AUDIO_AAC, 48000, 2);
            f.setByteBuffer("csd-0", ByteBuffer.wrap(asc));
            dec = MediaCodec.createDecoderByType(MediaFormat.MIMETYPE_AUDIO_AAC);
            dec.configure(f, null, null, 0);
            dec.start();
            int min = AudioTrack.getMinBufferSize(48000, AudioFormat.CHANNEL_OUT_STEREO, AudioFormat.ENCODING_PCM_16BIT);
            track = new AudioTrack(new AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_MEDIA)
                    .setContentType(AudioAttributes.CONTENT_TYPE_MOVIE).build(),
                    new AudioFormat.Builder().setSampleRate(48000).setChannelMask(AudioFormat.CHANNEL_OUT_STEREO)
                            .setEncoding(AudioFormat.ENCODING_PCM_16BIT).build(),
                    Math.max(min, 48000 * 4 / 10), AudioTrack.MODE_STREAM, 0); // ~100 ms
            track.play();
            t = new Thread(this, "beam-audio");
            t.start();
        }

        void offer(byte[] b, long pts) {
            if (!q.offer(new Object[]{b, pts})) { q.clear(); q.offer(new Object[]{b, pts}); } // atrasou: pula para o agora
        }

        @Override public void run() {
            MediaCodec.BufferInfo bi = new MediaCodec.BufferInfo();
            byte[] pcm = new byte[16384];
            try {
                while (run) {
                    Object[] p = q.poll(100, java.util.concurrent.TimeUnit.MILLISECONDS);
                    if (p != null) {
                        byte[] b = (byte[]) p[0];
                        int i = dec.dequeueInputBuffer(20000);
                        if (i >= 0) {
                            ByteBuffer bb = dec.getInputBuffer(i);
                            bb.clear();
                            bb.put(b);
                            dec.queueInputBuffer(i, 0, b.length, (Long) p[1], 0);
                        }
                    }
                    int o;
                    while ((o = dec.dequeueOutputBuffer(bi, 0)) >= 0) {
                        ByteBuffer ob = dec.getOutputBuffer(o);
                        if (bi.size > pcm.length) pcm = new byte[bi.size];
                        ob.position(bi.offset);
                        ob.get(pcm, 0, bi.size);
                        dec.releaseOutputBuffer(o, false);
                        track.write(pcm, 0, bi.size);
                    }
                }
            } catch (InterruptedException | RuntimeException ignored) { }
            stopCodec(dec);
            try { track.stop(); } catch (RuntimeException ignored) { }
            track.release();
        }

        void close() { run = false; t.interrupt(); }
    }

    private void closeNet() {
        Thread t = net;
        net = null;
        try { if (server != null) server.close(); } catch (IOException ignored) { }
        try { if (sock != null) sock.close(); } catch (IOException ignored) { }
        server = null;
        sock = null;
        if (t != null) t.interrupt();
    }

    private void stopAll() {
        closeNet();
        if (root != null) { try { wm.removeView(root); } catch (RuntimeException ignored) { } root = null; }
        stopSelf();
    }

    @Override public void onDestroy() { closeNet(); if (root != null) { try { wm.removeView(root); } catch (RuntimeException ignored) { } root = null; } super.onDestroy(); }
}
