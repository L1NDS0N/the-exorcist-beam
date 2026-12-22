package io.hy300.painel;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.Service;
import android.content.Intent;
import android.content.SharedPreferences;
import android.media.audiofx.AudioEffect;
import android.media.audiofx.DynamicsProcessing;
import android.media.audiofx.Equalizer;
import android.media.audiofx.LoudnessEnhancer;
import android.os.Build;
import android.os.IBinder;
import android.util.Log;

/**
 * Perfis de som do projetor. Aberto pelo agente (`am start-foreground-service --es profile X`);
 * prende efeitos na sessao de audio global (0), que valem para todos os apps, e fica em primeiro
 * plano (notificacao minima) para o fabricante nao matar o processo ao trocar de app.
 * Com "off" solta os efeitos e para: nada fica rodando.
 *
 * Preferido: DynamicsProcessing (API 28+): pre-ganho, EQ multibanda, compressor e limitador.
 * Se o firmware recusar, cai para Equalizer + LoudnessEnhancer na sessao 0.
 */
public class EqService extends Service {
    private static final String TAG = "BeamEq";
    static final int[] HZ = {60, 150, 400, 1000, 2400, 6000, 12000};
    private DynamicsProcessing dp;
    private Equalizer eq;
    private LoudnessEnhancer le;

    /** Curvas para um alto-falante pequeno: nada de grave profundo (so distorce). */
    static float[] preset(String p) {
        switch (p) {
            case "voice": return new float[]{-12, -6, -1, 3, 5, 2, 0};
            case "movie": return new float[]{-6, -1, 0, 1, 2, 2, 1};
            case "music": return new float[]{-4, 1, 0, -1, 1, 3, 2};
            case "night": return new float[]{-9, -3, 0, 2, 3, 0, -2};
            case "loud":  return new float[]{-10, -3, 0, 2, 3, 1, 0};
            default: return null;
        }
    }

    static float preGain(String p) {
        switch (p) {
            case "voice": return 1; case "movie": return 3; case "music": return 1;
            case "night": return 5; case "loud": return 8; default: return 0;
        }
    }

    @Override public IBinder onBind(Intent i) { return null; }

    @Override public int onStartCommand(Intent in, int flags, int startId) {
        foreground(); // obrigatorio depois de start-foreground-service, mesmo para parar
        SharedPreferences sp = getSharedPreferences("eq", MODE_PRIVATE);
        if (in != null && in.hasExtra("profile")) { // reinicio pelo sistema (START_STICKY) usa o salvo
            sp.edit().putString("profile", in.getStringExtra("profile"))
                    .putString("bands", str(in, "bands")).putString("hz", str(in, "hz")).putString("pre", str(in, "pre")).apply();
        }
        String p = sp.getString("profile", "off");
        release();
        if ("off".equals(p)) {
            stopForeground(true);
            stopSelf();
            return START_NOT_STICKY;
        }
        float[] hz = toFloats(sp.getString("hz", ""), null);
        float[] gains = preset(p);
        float pre = preGain(p);
        if ("custom".equals(p)) {
            gains = toFloats(sp.getString("bands", ""), new float[HZ.length]);
            pre = parse(sp.getString("pre", "0"));
        }
        if (hz == null || hz.length != gains.length) { hz = new float[HZ.length]; for (int i = 0; i < HZ.length; i++) hz[i] = HZ[i]; }
        if (!applyDynamics(p, hz, gains, pre)) applyLegacy(hz, gains, pre);
        return START_STICKY;
    }

    private boolean applyDynamics(String p, float[] hz, float[] gains, float pre) {
        if (Build.VERSION.SDK_INT < 28) return false;
        try {
            int n = hz.length;
            boolean comp = "night".equals(p) || "movie".equals(p) || "loud".equals(p);
            DynamicsProcessing.Config cfg = new DynamicsProcessing.Config.Builder(
                    DynamicsProcessing.VARIANT_FAVOR_FREQUENCY_RESOLUTION, 2,
                    true, n, comp, 1, false, 0, true).build();
            dp = new DynamicsProcessing(0, 0, cfg);
            for (int i = 0; i < n; i++) {
                // corte = limite superior da banda (meio geometrico ate a proxima)
                float cut = i + 1 < n ? (float) Math.sqrt(hz[i] * hz[i + 1]) : 20000f;
                dp.setPreEqBandAllChannelsTo(i, new DynamicsProcessing.EqBand(true, cut, gains[i]));
            }
            if (comp) {
                boolean night = "night".equals(p);
                dp.setMbcBandAllChannelsTo(0, new DynamicsProcessing.MbcBand(true, 20000f, 10f, 200f,
                        night ? 4f : 2f, night ? -32f : -24f, 6f, -90f, 1f, 0f, night ? 4f : 2f));
            }
            // limitador logo abaixo de 0 dBFS: o pre-ganho nao estoura o alto-falante
            dp.setLimiterAllChannelsTo(new DynamicsProcessing.Limiter(true, true, 0, 1f, 60f, 10f,
                    "night".equals(p) ? -8f : -1.5f, 0f));
            dp.setInputGainAllChannelsTo(pre);
            dp.setEnabled(true);
            Log.i(TAG, "perfil " + p + " (DynamicsProcessing)");
            return true;
        } catch (Throwable t) {
            Log.w(TAG, "DynamicsProcessing recusado na sessao 0: " + t);
            release();
            return false;
        }
    }

    private void applyLegacy(float[] hz, float[] gains, float pre) {
        try {
            eq = new Equalizer(0, 0);
            short[] r = eq.getBandLevelRange();
            for (short b = 0; b < eq.getNumberOfBands(); b++) {
                float c = eq.getCenterFreq(b) / 1000f; // mHz -> Hz
                int best = 0;
                for (int i = 1; i < hz.length; i++) if (Math.abs(Math.log(hz[i] / c)) < Math.abs(Math.log(hz[best] / c))) best = i;
                eq.setBandLevel(b, (short) Math.max(r[0], Math.min(r[1], gains[best] * 100)));
            }
            eq.setEnabled(true);
        } catch (Throwable t) { Log.w(TAG, "Equalizer recusado: " + t); }
        if (pre > 0) try {
            le = new LoudnessEnhancer(0);
            le.setTargetGain((int) (pre * 100));
            le.setEnabled(true);
        } catch (Throwable t) { Log.w(TAG, "LoudnessEnhancer recusado: " + t); }
        Log.i(TAG, "perfil aplicado (Equalizer/LoudnessEnhancer)");
    }

    private void release() {
        for (AudioEffect e : new AudioEffect[]{dp, eq, le}) if (e != null) try { e.release(); } catch (Throwable ignored) { }
        dp = null; eq = null; le = null;
    }

    @Override public void onDestroy() { release(); super.onDestroy(); }

    private void foreground() {
        if (Build.VERSION.SDK_INT < 26) return;
        NotificationManager nm = getSystemService(NotificationManager.class);
        nm.createNotificationChannel(new NotificationChannel("eq", "Perfil de som", NotificationManager.IMPORTANCE_MIN));
        startForeground(5, new Notification.Builder(this, "eq").setSmallIcon(android.R.drawable.ic_lock_silent_mode_off)
                .setContentTitle("The Exorcist Beam").setContentText("Perfil de som ativo").build());
    }

    private static String str(Intent in, String k) { String v = in.getStringExtra(k); return v == null ? "" : v; }

    private static float parse(String s) { try { return Float.parseFloat(s.trim()); } catch (Exception e) { return 0; } }

    private static float[] toFloats(String s, float[] def) {
        if (s == null || s.isEmpty()) return def;
        String[] p = s.split(",");
        float[] f = new float[p.length];
        for (int i = 0; i < p.length; i++) f[i] = parse(p[i]);
        return f;
    }
}
