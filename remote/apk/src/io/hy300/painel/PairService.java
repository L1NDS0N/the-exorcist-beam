package io.hy300.painel;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.Service;
import android.content.Intent;
import android.graphics.Color;
import android.graphics.PixelFormat;
import android.graphics.drawable.GradientDrawable;
import android.os.Build;
import android.os.Handler;
import android.os.IBinder;
import android.provider.Settings;
import android.view.Gravity;
import android.view.KeyEvent;
import android.view.WindowManager;
import android.widget.Button;
import android.widget.FrameLayout;

/**
 * QR de login/pareamento como sobreposicao (TYPE_APPLICATION_OVERLAY), aberto pelo agente com
 * `am start-foreground-service`. Antes era a PairActivity, mas o patch do fabricante mata o app em
 * primeiro plano quando outra activity assume a tela (ex.: a musica que estava tocando fechava ao
 * terminar o login). Aqui o app de baixo continua resumido e sem perder o foco de audio; a janela so
 * pega o controle remoto para o botao Fechar (BACK tambem fecha) e some no fim (ttl, close, login).
 */
public class PairService extends Service {
    private final Handler handler = new Handler();
    private final Runnable closer = this::close;
    private WindowManager wm;
    private FrameLayout view;
    private PairActivity.QrView qr;

    @Override public IBinder onBind(Intent i) { return null; }

    @Override public int onStartCommand(Intent in, int flags, int startId) {
        foreground();
        if (in == null || in.getBooleanExtra("close", false) || in.getStringExtra("qr") == null) {
            close();
            return START_NOT_STICKY;
        }
        if (Build.VERSION.SDK_INT >= 23 && !Settings.canDrawOverlays(this)) { fallback(in); return START_NOT_STICKY; }
        if (wm == null) wm = (WindowManager) getSystemService(WINDOW_SERVICE);
        if (view == null) {
            qr = new PairActivity.QrView(this);
            view = new FrameLayout(this) {
                @Override public boolean dispatchKeyEvent(KeyEvent e) {
                    if (e.getKeyCode() == KeyEvent.KEYCODE_BACK) {
                        if (e.getAction() == KeyEvent.ACTION_UP) close();
                        return true;
                    }
                    return super.dispatchKeyEvent(e);
                }
            };
            view.addView(qr, new FrameLayout.LayoutParams(-1, -1));
            Button bt = new Button(this);
            bt.setText("Fechar");
            bt.setAllCaps(false);
            bt.setTextColor(Color.rgb(18, 18, 22));
            GradientDrawable bg = new GradientDrawable();
            bg.setColor(Color.rgb(206, 203, 246));
            bg.setCornerRadius(14);
            bt.setBackground(bg);
            bt.setOnClickListener(v -> close());
            FrameLayout.LayoutParams blp = new FrameLayout.LayoutParams(-2, -2, Gravity.TOP | Gravity.END);
            blp.setMargins(0, 24, 24, 0);
            view.addView(bt, blp);
            WindowManager.LayoutParams lp = new WindowManager.LayoutParams(
                    WindowManager.LayoutParams.MATCH_PARENT, WindowManager.LayoutParams.MATCH_PARENT,
                    Build.VERSION.SDK_INT >= 26 ? WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY
                            : WindowManager.LayoutParams.TYPE_PHONE,
                    WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON | WindowManager.LayoutParams.FLAG_LAYOUT_IN_SCREEN,
                    PixelFormat.OPAQUE);
            try { wm.addView(view, lp); }
            catch (RuntimeException e) { view = null; fallback(in); return START_NOT_STICKY; }
            bt.requestFocus();
        }
        qr.rows = in.getStringExtra("qr").split(",");
        qr.code = in.getStringExtra("code");
        qr.host = in.getStringExtra("host");
        qr.caption = in.getStringExtra("caption");
        qr.invalidate();
        handler.removeCallbacks(closer);
        handler.postDelayed(closer, in.getIntExtra("ttl", 120) * 1000L);
        return START_NOT_STICKY;
    }

    /** Sem permissao de sobreposicao: cai para a tela propria (fecha o app da frente, mas mostra o QR). */
    private void fallback(Intent in) {
        startActivity(new Intent(in).setClass(this, PairActivity.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK));
        if (view == null) stopSelf();
    }

    private void foreground() {
        if (Build.VERSION.SDK_INT < 26) return;
        NotificationManager nm = getSystemService(NotificationManager.class);
        nm.createNotificationChannel(new NotificationChannel("alert", "Avisos", NotificationManager.IMPORTANCE_MIN));
        startForeground(3, new Notification.Builder(this, "alert").setSmallIcon(android.R.drawable.stat_sys_warning)
                .setContentTitle("The Exorcist Beam").setContentText("QR de login na tela").build());
    }

    private void close() {
        handler.removeCallbacks(closer);
        if (view != null) {
            try { wm.removeView(view); } catch (RuntimeException ignored) { }
            view = null;
        }
        stopSelf();
    }

    @Override public void onDestroy() { close(); super.onDestroy(); }
}
