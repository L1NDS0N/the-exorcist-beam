package io.hy300.painel;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.Service;
import android.content.Intent;
import android.graphics.PixelFormat;
import android.os.Build;
import android.os.IBinder;
import android.provider.Settings;
import android.view.KeyEvent;
import android.view.View;
import android.view.WindowManager;
import android.widget.FrameLayout;

/**
 * Aviso como sobreposicao (TYPE_APPLICATION_OVERLAY), aberto pelo agente com `am start-foreground-service`.
 * Nao troca de activity: o app de baixo (ex.: Prime Video) continua resumido. O patch do fabricante
 * mata o app em primeiro plano quando outra activity assume a tela, por isso a AlertActivity
 * ficou so como reserva. A janela e focavel para receber o controle remoto.
 */
public class AlertService extends Service {
    private WindowManager wm;
    private View view;
    private AlertCard card;
    private ToastStack toasts;

    @Override public IBinder onBind(Intent i) { return null; }

    @Override public int onStartCommand(Intent in, int flags, int startId) {
        foreground();
        if (!AlertCard.valid(in)) { if (view == null) stopSelf(); return START_NOT_STICKY; }
        if (in.getBooleanExtra("dismiss", false)) { // o agente fecha o aviso (ex.: autocadastro confirmado)
            if (toasts != null && toasts.dismiss(in.getStringExtra("id"))) { }
            else if (card != null && in.getStringExtra("id").equals(card.id)) { card.silence(); close(); }
            else if (view == null) stopSelf();
            return START_NOT_STICKY;
        }
        if (Build.VERSION.SDK_INT >= 23 && !Settings.canDrawOverlays(this)) {
            // sem permissao: cai para a tela propria
            Intent a = new Intent(in).setClass(this, AlertActivity.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            startActivity(a);
            if (view == null) stopSelf();
            return START_NOT_STICKY;
        }
        if (wm == null) wm = (WindowManager) getSystemService(WINDOW_SERVICE);
        if ("toast".equals(in.getStringExtra("style"))) { // aviso discreto: canto, sem foco nem toque
            if (toasts == null) toasts = new ToastStack(this, wm, () -> { if (view == null) stopSelf(); });
            if (toasts.show(in)) return START_NOT_STICKY;
        }
        if (card == null) card = new AlertCard(this, this::close);
        FrameLayout root = new FrameLayout(this) {
            @Override public boolean dispatchKeyEvent(KeyEvent e) {
                if (e.getKeyCode() == KeyEvent.KEYCODE_BACK) {
                    if (e.getAction() == KeyEvent.ACTION_UP) card.answer(0);
                    return true;
                }
                return super.dispatchKeyEvent(e);
            }
        };
        root.addView(card.build(in), new FrameLayout.LayoutParams(-1, -1));
        removeView();
        WindowManager.LayoutParams lp = new WindowManager.LayoutParams(
                WindowManager.LayoutParams.MATCH_PARENT, WindowManager.LayoutParams.MATCH_PARENT,
                Build.VERSION.SDK_INT >= 26 ? WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY
                        : WindowManager.LayoutParams.TYPE_PHONE,
                WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON | WindowManager.LayoutParams.FLAG_LAYOUT_IN_SCREEN
                        | (in.getBooleanExtra("nofocus", false) ? WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE : 0),
                PixelFormat.TRANSLUCENT);
        try {
            wm.addView(root, lp);
            view = root;
        } catch (RuntimeException e) {
            card.stop();
            Intent a = new Intent(in).setClass(this, AlertActivity.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            startActivity(a);
            stopSelf();
            return START_NOT_STICKY;
        }
        if (card.first != null) card.first.requestFocus();
        return START_NOT_STICKY;
    }

    /** O agente usa `am start-foreground-service` (o Android bloqueia startservice em segundo plano). */
    private void foreground() {
        if (Build.VERSION.SDK_INT < 26) return;
        NotificationManager nm = getSystemService(NotificationManager.class);
        nm.createNotificationChannel(new NotificationChannel("alert", "Avisos", NotificationManager.IMPORTANCE_MIN));
        startForeground(2, new Notification.Builder(this, "alert").setSmallIcon(android.R.drawable.stat_sys_warning)
                .setContentTitle("The Exorcist Beam").setContentText("Aviso na tela").build());
    }

    private void removeView() {
        if (view != null) {
            try { wm.removeView(view); } catch (RuntimeException ignored) { }
            view = null;
        }
    }

    private void close() { removeView(); if (toasts == null || toasts.empty()) stopSelf(); }

    @Override public void onDestroy() { if (card != null) card.stop(); if (toasts != null) toasts.stop(); removeView(); super.onDestroy(); }
}
