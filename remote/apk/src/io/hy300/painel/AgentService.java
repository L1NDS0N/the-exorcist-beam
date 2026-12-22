package io.hy300.painel;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.Service;
import android.content.Intent;
import android.os.IBinder;

/** Servico curto em primeiro plano: sobe o agente (o fabricante congela processos em segundo plano) e encerra. */
public class AgentService extends Service {
    private volatile boolean running;

    @Override public int onStartCommand(Intent i, int flags, int id) {
        NotificationManager nm = getSystemService(NotificationManager.class);
        nm.createNotificationChannel(new NotificationChannel("agent", "Servidor", NotificationManager.IMPORTANCE_MIN));
        Notification n = new Notification.Builder(this, "agent").setSmallIcon(android.R.drawable.stat_notify_sync)
                .setContentTitle("The Exorcist Beam").setContentText("Iniciando o servidor…").build();
        startForeground(1, n);
        if (!running) {
            running = true;
            new Thread(() -> {
                BootReceiver.startAgent();
                running = false;
                stopSelf();
            }).start();
        }
        return START_NOT_STICKY;
    }

    @Override public IBinder onBind(Intent i) { return null; }
}
