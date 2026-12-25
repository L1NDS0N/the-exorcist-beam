package io.exorcist.beam;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.content.pm.PackageManager;
import android.hardware.display.DisplayManager;
import android.hardware.display.VirtualDisplay;
import android.media.AudioAttributes;
import android.media.AudioFormat;
import android.media.AudioPlaybackCaptureConfiguration;
import android.media.AudioRecord;
import android.media.MediaCodec;
import android.media.MediaCodecInfo;
import android.media.MediaFormat;
import android.media.projection.MediaProjection;
import android.media.projection.MediaProjectionManager;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.os.HandlerThread;
import android.os.IBinder;
import android.util.DisplayMetrics;
import android.util.Log;
import android.view.Display;
import android.view.Surface;

import java.io.DataOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.net.InetSocketAddress;
import java.net.Socket;
import java.nio.ByteBuffer;
import java.nio.charset.StandardCharsets;
import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.Iterator;
import java.util.List;

/**
 * Captura a tela (MediaProjection -> VirtualDisplay -> encoder H.264 por hardware) e o som dos apps
 * (AudioPlaybackCapture -> AAC) e manda tudo por TCP direto ao receptor do projetor (porta 8302).
 * Protocolo descrito em remote/apk/.../MirrorService.java. Taxa de bits adaptativa: se a rede
 * nao da conta, descarta quadros atrasados, pede quadro-chave e baixa a taxa; com folga, sobe aos poucos.
 */
public class MirrorService extends Service {
    static final String START = "io.exorcist.beam.START", STOP = "io.exorcist.beam.STOP";
    static volatile boolean running;
    private static final String TAG = "BeamSend";
    private static final int MAX_LONG = 1280, MAX_SHORT = 720, FPS = 30;
    private static final int BR_MIN = 800_000, BR_START = 4_000_000, BR_MAX = 6_000_000;

    private MediaProjection mp;
    private VirtualDisplay vd;
    private volatile MediaCodec venc;
    private int vw, vh;
    private volatile int bitrate = BR_START;
    private HandlerThread ht;
    private Handler bg;
    private Sender out;
    private Socket sock;
    private volatile boolean audioRun;
    private Thread audioThread;
    private volatile boolean locked;
    private DisplayManager.DisplayListener dl;

    private final BroadcastReceiver screen = new BroadcastReceiver() {
        @Override public void onReceive(Context c, Intent i) {
            locked = Intent.ACTION_SCREEN_OFF.equals(i.getAction());
            Sender s = out;
            if (s != null) s.text(locked ? "Tela do celular bloqueada: a imagem fica preta, o som continua." : "");
            notifyState(locked ? "Tela bloqueada: imagem preta, o som continua" : "Espelhando no projetor");
        }
    };

    /** Permissoes que faltam pedir antes de espelhar: som dos apps e, na versao da loja, o aviso com o botao Parar. */
    static String[] missing(Context c) {
        List<String> l = new ArrayList<>();
        if (c.checkSelfPermission(android.Manifest.permission.RECORD_AUDIO) != PackageManager.PERMISSION_GRANTED) l.add(android.Manifest.permission.RECORD_AUDIO);
        String notify = "android.permission.POST_NOTIFICATIONS"; // Android 13; o android.jar 30 nao tem a constante
        if (Build.VERSION.SDK_INT >= 33 && c.getApplicationInfo().targetSdkVersion >= 33
                && c.checkSelfPermission(notify) != PackageManager.PERMISSION_GRANTED) l.add(notify);
        return l.toArray(new String[0]);
    }

    @Override public IBinder onBind(Intent i) { return null; }

    @Override public int onStartCommand(Intent in, int flags, int startId) {
        String a = in == null ? null : in.getAction();
        if (STOP.equals(a) || !START.equals(a)) { stopAll(); return START_NOT_STICKY; }
        Notification n = notification("Conectando ao projetor…");
        startForeground(1, n, android.content.pm.ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PROJECTION
                | (checkSelfPermission(android.Manifest.permission.RECORD_AUDIO) == PackageManager.PERMISSION_GRANTED
                        ? android.content.pm.ServiceInfo.FOREGROUND_SERVICE_TYPE_MICROPHONE : 0)); // Android 11+: sem o tipo microphone o som capturado vira silencio fora do app
        cleanup();
        running = true;
        final int code = in.getIntExtra("code", 0);
        final Intent data = in.getParcelableExtra("data");
        final String base = in.getStringExtra("base"), ticket = in.getStringExtra("ticket");
        MediaProjectionManager m = getSystemService(MediaProjectionManager.class);
        try { mp = m.getMediaProjection(code, data); } catch (RuntimeException e) { mp = null; }
        if (mp == null) { stopAll(); return START_NOT_STICKY; }
        ht = new HandlerThread("beam-bg");
        ht.start();
        bg = new Handler(ht.getLooper());
        mp.registerCallback(new MediaProjection.Callback() {
            @Override public void onStop() { bg.post(MirrorService.this::stopAll); }
        }, bg);
        bg.post(() -> connect(base, ticket));
        return START_NOT_STICKY;
    }

    private void connect(String base, String ticket) {
        try {
            Panel.Session s = Panel.claim(this, base, ticket);
            Socket so = null;
            IOException last = null;
            for (int i = 0; i < 12 && so == null; i++) { // o receptor leva ~1 s para abrir no projetor
                try {
                    Socket t = new Socket();
                    t.connect(new InetSocketAddress(s.host, s.port), 3000);
                    so = t;
                } catch (IOException e) { last = e; Thread.sleep(500); }
            }
            if (so == null) throw last != null ? last : new IOException("sem conexão");
            so.setTcpNoDelay(true);
            so.setSendBufferSize(256 * 1024);
            so.setSoTimeout(5000);
            String nc = Seal.nonce();
            so.getOutputStream().write((s.enc ? "BEAM2 " + nc + " " + Seal.proof(s.key, "celular", nc) + "\n" : "BEAM1 " + s.key + "\n").getBytes(StandardCharsets.US_ASCII));
            InputStream in = so.getInputStream();
            StringBuilder ok = new StringBuilder();
            for (int c; (c = in.read()) != -1 && c != '\n' && ok.length() < 160; ) ok.append((char) c);
            String[] h = ok.toString().split(" ");
            boolean good = s.enc ? h.length == 3 && "OK".equals(h[0]) && Seal.same(h[2], Seal.proof(s.key, "projetor", nc + " " + h[1]))
                    : "OK".equals(ok.toString());
            if (!good) throw new IOException("o projetor recusou a conexão");
            so.setSoTimeout(0);
            sock = so;
            out = new Sender(new DataOutputStream(so.getOutputStream()), s.enc ? new Seal(s.key, nc, h[1]) : null);
            out.start();
            startVideo();
            startAudio();
            DisplayManager dm = getSystemService(DisplayManager.class);
            dl = new DisplayManager.DisplayListener() {
                @Override public void onDisplayAdded(int id) { }
                @Override public void onDisplayRemoved(int id) { }
                @Override public void onDisplayChanged(int id) { if (id == Display.DEFAULT_DISPLAY) rotate(); }
            };
            dm.registerDisplayListener(dl, bg);
            IntentFilter f = new IntentFilter(Intent.ACTION_SCREEN_OFF);
            f.addAction(Intent.ACTION_SCREEN_ON);
            registerReceiver(screen, f);
            notifyState("Espelhando no projetor");
        } catch (Exception e) {
            Log.w(TAG, "conexao", e);
            notifyState("Falhou: " + e.getMessage());
            final String msg = e.getMessage();
            bg.postDelayed(() -> { cleanup(); running = false; stopForeground(true); notifyError(msg); stopSelf(); }, 100);
        }
    }

    private int[] size() {
        DisplayMetrics dm = new DisplayMetrics();
        getSystemService(DisplayManager.class).getDisplay(Display.DEFAULT_DISPLAY).getRealMetrics(dm);
        int w = dm.widthPixels, h = dm.heightPixels;
        int lg = Math.max(w, h), sh = Math.min(w, h);
        double k = Math.min(1.0, Math.min((double) MAX_LONG / lg, (double) MAX_SHORT / sh));
        return new int[]{(int) (w * k) / 16 * 16, (int) (h * k) / 16 * 16, dm.densityDpi};
    }

    private MediaCodec newEncoder(int w, int h) throws IOException {
        MediaFormat f = MediaFormat.createVideoFormat(MediaFormat.MIMETYPE_VIDEO_AVC, w, h);
        f.setInteger(MediaFormat.KEY_COLOR_FORMAT, MediaCodecInfo.CodecCapabilities.COLOR_FormatSurface);
        f.setInteger(MediaFormat.KEY_BIT_RATE, bitrate);
        f.setInteger(MediaFormat.KEY_FRAME_RATE, FPS);
        f.setInteger(MediaFormat.KEY_I_FRAME_INTERVAL, 2);
        f.setLong(MediaFormat.KEY_REPEAT_PREVIOUS_FRAME_AFTER, 100_000); // tela parada ainda manda quadros
        f.setInteger(MediaFormat.KEY_PRIORITY, 0); // tempo real
        if (Build.VERSION.SDK_INT >= 30) f.setInteger(MediaFormat.KEY_LATENCY, 1);
        MediaCodec c = MediaCodec.createEncoderByType(MediaFormat.MIMETYPE_VIDEO_AVC);
        c.configure(f, null, null, MediaCodec.CONFIGURE_FLAG_ENCODE);
        return c;
    }

    private void startVideo() throws IOException {
        int[] s = size();
        vw = s[0]; vh = s[1];
        MediaCodec c = newEncoder(vw, vh);
        Surface in = c.createInputSurface();
        c.start();
        venc = c;
        drain(c);
        vd = mp.createVirtualDisplay("beam", vw, vh, s[2], DisplayManager.VIRTUAL_DISPLAY_FLAG_AUTO_MIRROR, in, null, null);
    }

    /** Girou o celular: novo encoder na nova proporcao, mesma VirtualDisplay. */
    private void rotate() {
        if (vd == null) return;
        int[] s = size();
        if (s[0] == vw && s[1] == vh) return;
        try {
            MediaCodec old = venc;
            vw = s[0]; vh = s[1];
            MediaCodec c = newEncoder(vw, vh);
            Surface in = c.createInputSurface();
            c.start();
            venc = c;
            drain(c);
            vd.resize(vw, vh, s[2]);
            vd.setSurface(in);
            release(old);
        } catch (IOException | RuntimeException e) { Log.w(TAG, "rotacao", e); }
    }

    private void drain(final MediaCodec c) {
        new Thread(() -> {
            MediaCodec.BufferInfo bi = new MediaCodec.BufferInfo();
            boolean cfg = false;
            try {
                while (venc == c) {
                    int o = c.dequeueOutputBuffer(bi, 100000);
                    if (o == MediaCodec.INFO_OUTPUT_FORMAT_CHANGED) {
                        MediaFormat f = c.getOutputFormat();
                        ByteBuffer s0 = f.getByteBuffer("csd-0"), s1 = f.getByteBuffer("csd-1");
                        if (s0 != null && s1 != null) {
                            byte[] b = new byte[s0.remaining() + s1.remaining()];
                            s0.get(b, 0, s0.remaining());
                            s1.get(b, b.length - s1.remaining(), s1.remaining());
                            out.put(1, 0, 0, b);
                            cfg = true;
                        }
                    } else if (o >= 0) {
                        ByteBuffer bb = c.getOutputBuffer(o);
                        byte[] b = new byte[bi.size];
                        bb.position(bi.offset);
                        bb.get(b);
                        c.releaseOutputBuffer(o, false);
                        if ((bi.flags & MediaCodec.BUFFER_FLAG_CODEC_CONFIG) != 0) {
                            if (!cfg) out.put(1, 0, 0, b);
                            cfg = true;
                        } else if (b.length > 0) {
                            out.put(2, (bi.flags & MediaCodec.BUFFER_FLAG_KEY_FRAME) != 0 ? 1 : 0, bi.presentationTimeUs, b);
                        }
                    }
                }
            } catch (RuntimeException ignored) { } // encoder liberado
        }, "beam-venc").start();
    }

    private void startAudio() {
        if (checkSelfPermission(android.Manifest.permission.RECORD_AUDIO) != PackageManager.PERMISSION_GRANTED) return;
        audioRun = true;
        audioThread = new Thread(this::audioLoop, "beam-audio");
        audioThread.start();
    }

    private void audioLoop() {
        AudioRecord rec = null;
        MediaCodec enc = null;
        try {
            AudioPlaybackCaptureConfiguration cfg = new AudioPlaybackCaptureConfiguration.Builder(mp)
                    .addMatchingUsage(AudioAttributes.USAGE_MEDIA).addMatchingUsage(AudioAttributes.USAGE_GAME)
                    .addMatchingUsage(AudioAttributes.USAGE_UNKNOWN).build();
            AudioFormat af = new AudioFormat.Builder().setEncoding(AudioFormat.ENCODING_PCM_16BIT)
                    .setSampleRate(48000).setChannelMask(AudioFormat.CHANNEL_IN_STEREO).build();
            int min = AudioRecord.getMinBufferSize(48000, AudioFormat.CHANNEL_IN_STEREO, AudioFormat.ENCODING_PCM_16BIT);
            rec = new AudioRecord.Builder().setAudioPlaybackCaptureConfig(cfg).setAudioFormat(af)
                    .setBufferSizeInBytes(Math.max(min, 16384)).build();
            MediaFormat f = MediaFormat.createAudioFormat(MediaFormat.MIMETYPE_AUDIO_AAC, 48000, 2);
            f.setInteger(MediaFormat.KEY_AAC_PROFILE, MediaCodecInfo.CodecProfileLevel.AACObjectLC);
            f.setInteger(MediaFormat.KEY_BIT_RATE, 128000);
            f.setInteger(MediaFormat.KEY_MAX_INPUT_SIZE, 16384);
            enc = MediaCodec.createEncoderByType(MediaFormat.MIMETYPE_AUDIO_AAC);
            enc.configure(f, null, null, MediaCodec.CONFIGURE_FLAG_ENCODE);
            enc.start();
            rec.startRecording();
            byte[] pcm = new byte[4096]; // 1024 quadros estereo de 16 bits = 21 ms
            long frames = 0;
            MediaCodec.BufferInfo bi = new MediaCodec.BufferInfo();
            while (audioRun) {
                int n = rec.read(pcm, 0, pcm.length);
                if (n <= 0) continue;
                int i = enc.dequeueInputBuffer(20000);
                if (i >= 0) {
                    ByteBuffer bb = enc.getInputBuffer(i);
                    bb.clear();
                    bb.put(pcm, 0, n);
                    enc.queueInputBuffer(i, 0, n, frames * 1_000_000L / 48000, 0);
                    frames += n / 4;
                }
                int o;
                while ((o = enc.dequeueOutputBuffer(bi, 0)) >= 0) {
                    ByteBuffer ob = enc.getOutputBuffer(o);
                    byte[] b = new byte[bi.size];
                    ob.position(bi.offset);
                    ob.get(b);
                    enc.releaseOutputBuffer(o, false);
                    out.put((bi.flags & MediaCodec.BUFFER_FLAG_CODEC_CONFIG) != 0 ? 3 : 4, 0, bi.presentationTimeUs, b);
                }
            }
        } catch (IOException | RuntimeException e) {
            Log.w(TAG, "audio", e); // sem audio (ou o app bloqueia a captura): segue so com video
        } finally {
            if (rec != null) { try { rec.stop(); } catch (RuntimeException ignored) { } rec.release(); }
            if (enc != null) release(enc);
        }
    }

    private void lowerBitrate() {
        bitrate = Math.max(BR_MIN, bitrate * 7 / 10);
        applyBitrate(true);
    }

    private void raiseBitrate() {
        if (bitrate >= BR_MAX) return;
        bitrate = Math.min(BR_MAX, bitrate * 115 / 100);
        applyBitrate(false);
    }

    private void applyBitrate(boolean sync) {
        MediaCodec c = venc;
        if (c == null) return;
        Bundle p = new Bundle();
        p.putInt(MediaCodec.PARAMETER_KEY_VIDEO_BITRATE, bitrate);
        if (sync) p.putInt(MediaCodec.PARAMETER_KEY_REQUEST_SYNC_FRAME, 0);
        try { c.setParameters(p); } catch (RuntimeException ignored) { }
    }

    /** Fila de envio com descarte: video atrasado e jogado fora ate o proximo quadro-chave. */
    private final class Sender extends Thread {
        private static final int LIMIT = 400 * 1024; // ~0,5-1 s de video
        private final DataOutputStream o;
        private final Seal seal; // null = projetor sem o espelho cifrado
        private final ArrayDeque<Object[]> q = new ArrayDeque<>();
        private int bytes;
        private boolean waitKey;
        private volatile boolean dead;
        private long lastCongest, lastRaise;

        Sender(DataOutputStream o, Seal seal) { super("beam-send"); this.o = o; this.seal = seal; }

        void text(String s) { put(5, 0, 0, s.getBytes(StandardCharsets.UTF_8)); }

        synchronized void put(int type, int flags, long pts, byte[] b) {
            if (dead) return;
            boolean video = type == 2, key = (flags & 1) != 0;
            if (video && waitKey) { if (!key) return; waitKey = false; }
            if (video && !key && bytes > LIMIT) {
                for (Iterator<Object[]> it = q.iterator(); it.hasNext(); ) {
                    Object[] p = it.next();
                    if ((Integer) p[0] == 2) { bytes -= ((byte[]) p[3]).length; it.remove(); }
                }
                waitKey = true;
                lastCongest = System.currentTimeMillis();
                lowerBitrate();
                return;
            }
            q.add(new Object[]{type, flags, pts, b});
            bytes += b.length;
            notifyAll();
        }

        @Override public void run() {
            try {
                while (!dead) {
                    Object[] p;
                    synchronized (this) {
                        if (q.isEmpty()) wait(3000);
                        p = q.poll();
                        if (p != null) bytes -= ((byte[]) p[3]).length;
                    }
                    if (p == null) p = new Object[]{6, 0, 0L, new byte[0]}; // sinal de vida
                    byte[] b = (byte[]) p[3];
                    if (seal != null) seal.write(o, (Integer) p[0], (Integer) p[1], (Long) p[2], b);
                    else {
                        o.writeByte((Integer) p[0]);
                        o.writeByte((Integer) p[1]);
                        o.writeInt(b.length);
                        o.writeLong((Long) p[2]);
                        o.write(b);
                        o.flush();
                    }
                    long now = System.currentTimeMillis();
                    if (now - lastCongest > 5000 && now - lastRaise > 4000 && bytes < LIMIT / 8) { lastRaise = now; raiseBitrate(); }
                }
            } catch (IOException | InterruptedException e) {
                Log.i(TAG, "envio terminou: " + e);
            }
            dead = true;
            if (bg != null) bg.post(MirrorService.this::stopAll); // projetor fechou (Voltar no controle) ou rede caiu
        }

        void close() { dead = true; synchronized (this) { notifyAll(); } }
    }

    private static void release(MediaCodec c) {
        if (c == null) return;
        try { c.stop(); } catch (RuntimeException ignored) { }
        try { c.release(); } catch (RuntimeException ignored) { }
    }

    private void cleanup() {
        if (dl != null) { getSystemService(DisplayManager.class).unregisterDisplayListener(dl); dl = null; try { unregisterReceiver(screen); } catch (RuntimeException ignored) { } }
        audioRun = false;
        if (out != null) { out.close(); out = null; }
        if (sock != null) { try { sock.close(); } catch (IOException ignored) { } sock = null; }
        if (vd != null) { vd.release(); vd = null; }
        MediaCodec c = venc;
        venc = null;
        release(c);
        if (mp != null) { MediaProjection p = mp; mp = null; try { p.stop(); } catch (RuntimeException ignored) { } }
        bitrate = BR_START;
    }

    private void stopAll() {
        cleanup();
        running = false;
        android.service.quicksettings.TileService.requestListeningState(this, new android.content.ComponentName(this, MirrorTile.class)); // atalho apaga
        if (ht != null) { ht.quitSafely(); ht = null; }
        stopForeground(true);
        stopSelf();
    }

    @Override public void onDestroy() { cleanup(); running = false; if (ht != null) ht.quitSafely(); super.onDestroy(); }

    private Notification notification(String text) {
        NotificationManager nm = getSystemService(NotificationManager.class);
        nm.createNotificationChannel(new NotificationChannel("mirror", "Espelhamento", NotificationManager.IMPORTANCE_LOW));
        PendingIntent stop = PendingIntent.getService(this, 1, new Intent(this, MirrorService.class).setAction(STOP), PendingIntent.FLAG_IMMUTABLE);
        PendingIntent open = PendingIntent.getActivity(this, 2, new Intent(this, MainActivity.class), PendingIntent.FLAG_IMMUTABLE);
        return new Notification.Builder(this, "mirror").setSmallIcon(android.R.drawable.ic_menu_slideshow)
                .setContentTitle("Espelhando…").setContentText(text).setOngoing(true).setContentIntent(open)
                .addAction(new Notification.Action.Builder(null, "Parar", stop).build()).build();
    }

    private void notifyState(String text) { getSystemService(NotificationManager.class).notify(1, notification(text)); }

    private void notifyError(String msg) {
        getSystemService(NotificationManager.class).notify(2, new Notification.Builder(this, "mirror")
                .setSmallIcon(android.R.drawable.stat_notify_error).setContentTitle("Não deu para espelhar")
                .setContentText(msg == null ? "Erro de conexão" : msg).setStyle(new Notification.BigTextStyle().bigText(msg)).build());
    }
}
