package io.hy300.painel;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.Service;
import android.content.Intent;
import android.graphics.PixelFormat;
import android.graphics.drawable.GradientDrawable;
import android.media.AudioAttributes;
import android.media.AudioFocusRequest;
import android.media.AudioFormat;
import android.media.AudioManager;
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
import android.view.WindowManager;
import android.widget.TextView;

import java.io.DataInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.InetSocketAddress;
import java.net.Socket;
import java.nio.ByteBuffer;
import java.nio.ByteOrder;
import java.nio.charset.StandardCharsets;

/**
 * Falar no projetor ao vivo (#12). Aberto pelo agente (`am start-foreground-service`) quando alguem
 * abre o microfone no painel; le os quadros do servidor local (127.0.0.1:8301/talk/stream) e para
 * sozinho quando o fluxo termina (ninguem mais com o painel de fala aberto).
 *
 * Quadros (big-endian, cada um precedido do tamanho u16): [tipo u8][seq u16][ms u32][dados].
 * 1 Opus 48 kHz mono (MediaCodec "audio/opus", em software), 2 PCM 16 bits 16 kHz mono,
 * 3 inicio da fala (dados = nome; abaixa a midia e mostra o aviso), 4 fim da fala.
 *
 * Latencia: AudioTrack de baixa latencia com escrita sem bloqueio. O buffer de jitter e o proprio
 * AudioTrack (60 ms de silencio no inicio de cada fala); se o atraso passar de ~200 ms, os quadros
 * que nao cabem sao descartados em vez de acumular.
 */
public class TalkService extends Service {
    private static final String TAG = "BeamTalk";
    private static final int RATE = 48000;
    private final Handler ui = new Handler(Looper.getMainLooper());
    private volatile Thread net;
    private volatile Socket sock;
    private WindowManager wm;
    private TextView badge;
    private AudioManager am;
    private AudioFocusRequest focus;
    private AudioTrack track;
    private MediaCodec opus;

    @Override public IBinder onBind(Intent i) { return null; }

    @Override public int onStartCommand(Intent in, int flags, int startId) {
        foreground();
        if (net != null) return START_NOT_STICKY; // ja lendo
        Thread t = new Thread(this::serve, "beam-talk");
        net = t;
        t.start();
        return START_NOT_STICKY;
    }

    private void foreground() {
        if (Build.VERSION.SDK_INT < 26) return;
        NotificationManager nm = getSystemService(NotificationManager.class);
        nm.createNotificationChannel(new NotificationChannel("talk", "Falar no projetor", NotificationManager.IMPORTANCE_MIN));
        startForeground(4, new Notification.Builder(this, "talk").setSmallIcon(android.R.drawable.ic_btn_speak_now)
                .setContentTitle("The Exorcist Beam").setContentText("Microfone do painel aberto").build());
    }

    private void serve() {
        try {
            Socket s = new Socket();
            sock = s;
            s.setTcpNoDelay(true);
            s.connect(new InetSocketAddress("127.0.0.1", 8301), 3000);
            OutputStream o = s.getOutputStream();
            // HTTP/1.0: o agente responde sem chunked e fecha no fim
            o.write("GET /talk/stream HTTP/1.0\r\nHost: 127.0.0.1\r\n\r\n".getBytes(StandardCharsets.US_ASCII));
            o.flush();
            DataInputStream in = new DataInputStream(s.getInputStream());
            String status = line(in);
            if (!status.contains(" 200")) { Log.i(TAG, "sem fala: " + status); return; }
            while (!line(in).isEmpty()) { } // cabecalhos
            openTrack();
            byte[] buf = new byte[4096];
            while (true) {
                int n = in.readUnsignedShort();
                if (n < 7 || n > buf.length) throw new IOException("quadro invalido: " + n);
                in.readFully(buf, 0, n);
                switch (buf[0]) {
                    case 1: playOpus(buf, 7, n - 7); break;
                    case 2: playPcm16k(buf, 7, n - 7); break;
                    case 3: begin(new String(buf, 7, n - 7, StandardCharsets.UTF_8)); break;
                    case 4: end(); break;
                    default: break;
                }
            }
        } catch (IOException e) {
            Log.i(TAG, "fluxo encerrado: " + e.getMessage());
        } finally {
            end();
            release();
            net = null;
            ui.post(this::stopSelf);
        }
    }

    private static String line(InputStream in) throws IOException {
        StringBuilder b = new StringBuilder();
        for (int c; (c = in.read()) != '\n'; ) {
            if (c < 0) throw new IOException("fim");
            if (c != '\r') b.append((char) c);
        }
        return b.toString();
    }

    private void openTrack() {
        int min = AudioTrack.getMinBufferSize(RATE, AudioFormat.CHANNEL_OUT_MONO, AudioFormat.ENCODING_PCM_16BIT);
        int size = Math.max(min, RATE * 2 / 5); // ~200 ms: teto do atraso acumulado
        AudioAttributes attrs = new AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_MEDIA)
                .setContentType(AudioAttributes.CONTENT_TYPE_SPEECH).build();
        AudioFormat fmt = new AudioFormat.Builder().setSampleRate(RATE).setChannelMask(AudioFormat.CHANNEL_OUT_MONO)
                .setEncoding(AudioFormat.ENCODING_PCM_16BIT).build();
        if (Build.VERSION.SDK_INT >= 26) {
            track = new AudioTrack.Builder().setAudioAttributes(attrs).setAudioFormat(fmt).setBufferSizeInBytes(size)
                    .setPerformanceMode(AudioTrack.PERFORMANCE_MODE_LOW_LATENCY).setTransferMode(AudioTrack.MODE_STREAM).build();
        } else {
            track = new AudioTrack(attrs, fmt, size, AudioTrack.MODE_STREAM, AudioManager.AUDIO_SESSION_ID_GENERATE);
        }
        track.play();
        am = (AudioManager) getSystemService(AUDIO_SERVICE);
        if (Build.VERSION.SDK_INT >= 26) {
            focus = new AudioFocusRequest.Builder(AudioManager.AUDIOFOCUS_GAIN_TRANSIENT_MAY_DUCK).setAudioAttributes(attrs)
                    .setOnAudioFocusChangeListener(c -> { }).build();
        }
    }

    private void write(short[] pcm, int n) {
        if (track == null || n <= 0) return;
        if (Build.VERSION.SDK_INT >= 23) track.write(pcm, 0, n, AudioTrack.WRITE_NON_BLOCKING); // nao cabe = descarta
        else track.write(pcm, 0, n);
    }

    private boolean talking;

    private void begin(String who) {
        if (talking) return;
        talking = true;
        // ducking: a midia baixa enquanto alguem fala
        if (am != null) {
            if (focus != null) am.requestAudioFocus(focus);
            else am.requestAudioFocus(c -> { }, AudioManager.STREAM_MUSIC, AudioManager.AUDIOFOCUS_GAIN_TRANSIENT_MAY_DUCK);
        }
        write(new short[RATE * 60 / 1000], RATE * 60 / 1000); // 60 ms de folga contra o jitter da rede
        ui.post(() -> showBadge("\uD83C\uDF99 " + who + " falando"));
    }

    @SuppressWarnings("deprecation")
    private void end() {
        if (!talking) return;
        talking = false;
        if (am != null) {
            if (focus != null) am.abandonAudioFocusRequest(focus);
            else am.abandonAudioFocus(null);
        }
        ui.post(this::hideBadge);
    }

    private void playPcm16k(byte[] b, int off, int len) {
        int n = len / 2;
        short[] out = new short[n * 3];
        short prev = 0;
        for (int i = 0; i < n; i++) { // 16 kHz -> 48 kHz por interpolacao linear
            short v = (short) ((b[off + 2 * i] & 0xFF) | (b[off + 2 * i + 1] << 8));
            out[3 * i] = (short) ((2 * prev + v) / 3);
            out[3 * i + 1] = (short) ((prev + 2 * v) / 3);
            out[3 * i + 2] = v;
            prev = v;
        }
        write(out, out.length);
    }

    private long pts;

    private void playOpus(byte[] b, int off, int len) throws IOException {
        if (opus == null) opus = newOpus();
        if (opus == null) return;
        int i = opus.dequeueInputBuffer(5000);
        if (i >= 0) {
            ByteBuffer ib = opus.getInputBuffer(i);
            ib.clear();
            ib.put(b, off, len);
            opus.queueInputBuffer(i, 0, len, pts, 0);
            pts += 20000;
        }
        MediaCodec.BufferInfo info = new MediaCodec.BufferInfo();
        for (int o; (o = opus.dequeueOutputBuffer(info, 0)) != MediaCodec.INFO_TRY_AGAIN_LATER; ) {
            if (o < 0) continue; // formato/buffers mudaram
            ByteBuffer ob = opus.getOutputBuffer(o);
            short[] pcm = new short[info.size / 2];
            ob.position(info.offset);
            ob.order(ByteOrder.LITTLE_ENDIAN).asShortBuffer().get(pcm);
            opus.releaseOutputBuffer(o, false);
            write(pcm, pcm.length);
        }
    }

    /** Decodificador Opus do Android (software, leve): cabecalho OpusHead mono 48 kHz. */
    private static MediaCodec newOpus() {
        try {
            MediaFormat f = MediaFormat.createAudioFormat(MediaFormat.MIMETYPE_AUDIO_OPUS, RATE, 1);
            ByteBuffer head = ByteBuffer.allocate(19).order(ByteOrder.LITTLE_ENDIAN);
            head.put("OpusHead".getBytes(StandardCharsets.US_ASCII)).put((byte) 1).put((byte) 1)
                    .putShort((short) 312).putInt(RATE).putShort((short) 0).put((byte) 0);
            head.flip();
            f.setByteBuffer("csd-0", head);
            f.setByteBuffer("csd-1", ns(312L * 1000000000L / RATE)); // pre-skip
            f.setByteBuffer("csd-2", ns(80000000L));                 // seek pre-roll
            MediaCodec c = MediaCodec.createDecoderByType(MediaFormat.MIMETYPE_AUDIO_OPUS);
            c.configure(f, null, null, 0);
            c.start();
            return c;
        } catch (Exception e) {
            Log.w(TAG, "sem decodificador Opus", e);
            return null;
        }
    }

    private static ByteBuffer ns(long v) {
        ByteBuffer b = ByteBuffer.allocate(8).order(ByteOrder.nativeOrder());
        b.putLong(v).flip();
        return b;
    }

    private void showBadge(String text) {
        if (Build.VERSION.SDK_INT >= 23 && !Settings.canDrawOverlays(this)) return;
        if (badge != null) { badge.setText(text); return; }
        wm = (WindowManager) getSystemService(WINDOW_SERVICE);
        badge = new TextView(this);
        badge.setText(text);
        badge.setTextColor(0xFFFFFFFF);
        badge.setTextSize(18);
        badge.setPadding(28, 14, 28, 14);
        GradientDrawable bg = new GradientDrawable();
        bg.setColor(0xCC000000);
        bg.setCornerRadius(24);
        badge.setBackground(bg);
        WindowManager.LayoutParams lp = new WindowManager.LayoutParams(-2, -2,
                Build.VERSION.SDK_INT >= 26 ? WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY : WindowManager.LayoutParams.TYPE_PHONE,
                WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE | WindowManager.LayoutParams.FLAG_NOT_TOUCHABLE, PixelFormat.TRANSLUCENT);
        lp.gravity = Gravity.TOP | Gravity.END;
        lp.x = 24;
        lp.y = 24;
        try { wm.addView(badge, lp); } catch (RuntimeException e) { Log.w(TAG, "aviso", e); badge = null; }
    }

    private void hideBadge() {
        if (badge == null) return;
        try { wm.removeView(badge); } catch (RuntimeException ignored) { }
        badge = null;
    }

    private void release() {
        if (opus != null) { try { opus.stop(); opus.release(); } catch (RuntimeException ignored) { } opus = null; }
        if (track != null) { try { track.stop(); track.release(); } catch (RuntimeException ignored) { } track = null; }
    }

    @Override public void onDestroy() {
        Socket s = sock;
        if (s != null) { try { s.close(); } catch (IOException ignored) { } }
        hideBadge();
        super.onDestroy();
    }
}
