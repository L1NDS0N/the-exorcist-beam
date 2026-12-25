package io.hy300.painel;

import android.app.Activity;
import android.app.ActivityManager;
import android.content.Intent;
import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.graphics.Color;
import android.media.MediaPlayer;
import android.media.PlaybackParams;
import android.media.audiofx.Equalizer;
import android.media.audiofx.LoudnessEnhancer;
import android.net.Uri;
import android.os.Bundle;
import android.os.Handler;
import android.os.PowerManager;
import android.view.Gravity;
import android.view.View;
import android.view.WindowManager;
import android.widget.FrameLayout;
import android.widget.ImageView;
import android.widget.TextView;
import android.widget.VideoView;

import org.json.JSONObject;

import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.net.URL;
import java.util.List;

/**
 * Player do painel: video, musica, imagem e streams (m3u8). O agente abre com
 *   am start -n io.hy300.painel/.PlayerActivity --es id ID --es url U --es kind video|audio|image --es title T
 * e controla com  --es cmd play|pause|toggle|seek|rel|speed|boost|eq|stop  --es v VALOR
 * No fim de um video ou musica pergunta ao agente o proximo da fila e abre aqui mesmo.
 * Estado (so enquanto toca) em <externalFiles>/player.json.
 */
public class PlayerActivity extends Activity {
    private final Handler h = new Handler();
    private VideoView video;
    private ImageView image;
    private TextView overlay;
    private MediaPlayer mp;
    private LoudnessEnhancer boost;
    private Equalizer eq;
    private String kind = "", title = "", url = "", id;
    private int opened; // conta as midias abertas: resposta de uma anterior e descartada
    private boolean front;
    private float speed = 1f;
    private int boostMb = 0;
    private short eqPreset = -1;

    private final Runnable writer = new Runnable() {
        @Override public void run() { writeState(); h.postDelayed(this, 1000); }
    };
    private final Runnable hideOverlay = () -> overlay.setVisibility(View.GONE);

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        FrameLayout root = new FrameLayout(this);
        root.setBackgroundColor(Color.BLACK);
        video = new VideoView(this);
        root.addView(video, new FrameLayout.LayoutParams(-1, -1, Gravity.CENTER));
        image = new ImageView(this);
        image.setScaleType(ImageView.ScaleType.FIT_CENTER);
        root.addView(image, new FrameLayout.LayoutParams(-1, -1));
        overlay = new TextView(this);
        overlay.setTextColor(Color.WHITE);
        overlay.setTextSize(22);
        overlay.setBackgroundColor(Color.argb(150, 0, 0, 0));
        overlay.setPadding(28, 14, 28, 14);
        FrameLayout.LayoutParams op = new FrameLayout.LayoutParams(-2, -2, Gravity.BOTTOM | Gravity.START);
        op.setMargins(40, 0, 0, 40);
        root.addView(overlay, op);
        setContentView(root);
        video.setOnPreparedListener(p -> {
            mp = p;
            applyEffects();
            applySpeed();
            p.start();
        });
        video.setOnCompletionListener(p -> { writeState(); ended(); });
        video.setOnErrorListener((p, w, e) -> {
            say("Não deu para tocar este arquivo");
            final int n = opened;
            h.postDelayed(() -> { if (n == opened) ended(); }, 3000);
            return true;
        });
        handle(getIntent());
        h.post(writer);
    }

    @Override protected void onNewIntent(Intent i) { super.onNewIntent(i); handle(i); }

    @Override protected void onResume() { super.onResume(); front = true; }

    @Override protected void onPause() { front = false; super.onPause(); }

    /**
     * Acabou: o proximo da fila so toca se esta tela ainda estiver na frente, conferido antes e depois
     * da resposta. Com a luz apagada ou outro app aberto nada muda. Agente antigo nao manda o id.
     */
    private void ended() {
        if (!front || id == null) return;
        final String was = id;
        final int n = opened;
        new Thread(() -> {
            final String r;
            try { r = MainActivity.http("POST", "/player/ended", new JSONObject().put("id", was).toString(), 3000); }
            catch (Exception e) { return; }
            h.post(() -> { if (n == opened && !r.trim().isEmpty() && onTop()) next(r); });
        }).start();
    }

    /**
     * front so muda quando o onPause chega, um pouco depois de a pessoa sair. Aqui pergunta ao sistema
     * na hora (a lista traz as telas deste app e a Home): abrir o YouTube tomaria a frente de novo.
     */
    private boolean onTop() {
        if (!front || isFinishing() || !((PowerManager) getSystemService(POWER_SERVICE)).isInteractive()) return false;
        List<ActivityManager.RunningTaskInfo> t = ((ActivityManager) getSystemService(ACTIVITY_SERVICE)).getRunningTasks(1);
        return t.isEmpty() || getComponentName().equals(t.get(0).topActivity);
    }

    private void next(String json) {
        try {
            JSONObject o = new JSONObject(json);
            if ("web".equals(o.getString("kind"))) { // YouTube: abre no app dele e a sequencia para ali
                startActivity(new Intent(Intent.ACTION_VIEW, Uri.parse(o.getString("url"))).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK));
                return;
            }
            open(new Intent().putExtra("id", o.getString("id")).putExtra("url", o.getString("url"))
                    .putExtra("kind", o.getString("kind")).putExtra("title", o.getString("title")));
            writeState();
        } catch (Exception e) { say("Não deu para abrir o próximo da fila"); }
    }

    private void say(String s) {
        overlay.setText(s);
        overlay.setVisibility(View.VISIBLE);
        h.removeCallbacks(hideOverlay);
        h.postDelayed(hideOverlay, 3000);
    }

    private void handle(Intent in) {
        String cmd = in.getStringExtra("cmd");
        if (cmd == null) { open(in); return; }
        String v = in.getStringExtra("v");
        try {
            switch (cmd) {
                case "play": video.start(); say("▶"); break;
                case "pause": video.pause(); say("⏸"); break;
                case "toggle": if (video.isPlaying()) video.pause(); else video.start(); say(video.isPlaying() ? "▶" : "⏸"); break;
                case "seek": video.seekTo(Integer.parseInt(v)); break;
                case "rel": video.seekTo(Math.max(0, video.getCurrentPosition() + Integer.parseInt(v))); say((Integer.parseInt(v) > 0 ? "⏩ " : "⏪ ") + Math.abs(Integer.parseInt(v) / 1000) + " s"); break;
                case "speed": speed = Float.parseFloat(v); applySpeed(); say("Velocidade " + v + "×"); break;
                case "boost": boostMb = Integer.parseInt(v); applyEffects(); say(boostMb > 0 ? "Volume extra +" + (boostMb / 100) + " dB" : "Volume extra desligado"); break;
                case "eq": eqPreset = Short.parseShort(v); applyEffects(); say("Perfil: " + presetName()); break;
                case "stop": finish(); break;
            }
        } catch (Exception e) { say("Comando inválido"); }
        writeState();
    }

    private void open(Intent in) {
        opened++;
        id = in.getStringExtra("id");
        url = in.getStringExtra("url");
        kind = in.getStringExtra("kind");
        title = in.getStringExtra("title");
        if (url == null || !(url.startsWith("http://") || url.startsWith("https://"))) { finish(); return; }
        if (title == null) title = "";
        mp = null;
        if ("image".equals(kind)) {
            video.stopPlayback();
            video.setVisibility(View.GONE);
            image.setVisibility(View.VISIBLE);
            image.setImageBitmap(null);
            final String u = url;
            new Thread(() -> {
                try (InputStream s = new URL(u).openStream()) {
                    BitmapFactory.Options o = new BitmapFactory.Options();
                    o.inSampleSize = 1;
                    final Bitmap bm = BitmapFactory.decodeStream(s, null, o);
                    h.post(() -> image.setImageBitmap(bm));
                } catch (Exception e) { h.post(() -> say("Não deu para abrir a imagem")); }
            }).start();
        } else {
            image.setVisibility(View.GONE);
            video.setVisibility(View.VISIBLE);
            video.setVideoURI(Uri.parse(url));
        }
        say(("audio".equals(kind) ? "♪ " : "") + title);
    }

    private void applySpeed() {
        if (mp == null) return;
        try {
            boolean playing = mp.isPlaying();
            PlaybackParams pp = mp.getPlaybackParams().setSpeed(speed);
            mp.setPlaybackParams(pp);
            if (!playing) mp.pause();
        } catch (Exception ignored) { }
    }

    private void applyEffects() {
        if (mp == null) return;
        int session = mp.getAudioSessionId();
        try {
            if (boost == null) boost = new LoudnessEnhancer(session);
            boost.setTargetGain(boostMb);
            boost.setEnabled(boostMb > 0);
        } catch (Exception ignored) { }
        try {
            if (eq == null) eq = new Equalizer(0, session);
            if (eqPreset >= 0 && eqPreset < eq.getNumberOfPresets()) { eq.usePreset(eqPreset); eq.setEnabled(true); }
            else eq.setEnabled(false);
        } catch (Exception ignored) { }
    }

    private String presetName() {
        try { return eqPreset < 0 || eq == null ? "Normal" : eq.getPresetName(eqPreset); } catch (Exception e) { return "?"; }
    }

    private static String esc(String s) { return s == null ? "" : s.replace("\\", "\\\\").replace("\"", "\\\""); }

    private void writeState() {
        try {
            StringBuilder presets = new StringBuilder("[");
            if (eq != null) for (short i = 0; i < eq.getNumberOfPresets(); i++) presets.append(i == 0 ? "" : ",").append('"').append(esc(eq.getPresetName(i))).append('"');
            presets.append("]");
            boolean img = "image".equals(kind);
            String json = "{\"title\":\"" + esc(title) + "\",\"kind\":\"" + esc(kind) + "\",\"playing\":" + (!img && video.isPlaying())
                    + ",\"position\":" + (img ? 0 : video.getCurrentPosition()) + ",\"duration\":" + (img ? 0 : Math.max(0, video.getDuration()))
                    + ",\"speed\":" + speed + ",\"boost\":" + boostMb + ",\"eq\":" + eqPreset + ",\"presets\":" + presets
                    + ",\"at\":" + System.currentTimeMillis() + "}";
            File dir = getExternalFilesDir(null);
            if (dir == null) return;
            File tmp = new File(dir, "player.tmp");
            FileOutputStream o = new FileOutputStream(tmp);
            o.write(json.getBytes("UTF-8"));
            o.close();
            tmp.renameTo(new File(dir, "player.json"));
        } catch (Exception ignored) { }
    }

    @Override protected void onDestroy() {
        h.removeCallbacksAndMessages(null);
        try { if (boost != null) boost.release(); if (eq != null) eq.release(); } catch (Exception ignored) { }
        File dir = getExternalFilesDir(null);
        if (dir != null) new File(dir, "player.json").delete();
        super.onDestroy();
    }
}
