package io.hy300.painel;

import android.app.Activity;
import android.content.Context;
import android.content.Intent;
import android.graphics.Canvas;
import android.graphics.Color;
import android.graphics.Paint;
import android.graphics.Typeface;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.view.KeyEvent;
import android.view.View;

import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.URL;

/**
 * Tela do app na grade do projetor (issue #29): QR grande com o endereço do painel e, abaixo,
 * o link e a porta. O endereço vem do agente (servidor local 127.0.0.1:8301/access), que já
 * sabe o IP da rede, a porta e o domínio. Se o agente não responder, tenta subi-lo.
 */
public class MainActivity extends Activity {
    private final Handler ui = new Handler(Looper.getMainLooper());
    private AccessView view;
    private boolean started, visible;

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        view = new AccessView(this);
        view.setFocusable(true);
        view.setSystemUiVisibility(View.SYSTEM_UI_FLAG_FULLSCREEN | View.SYSTEM_UI_FLAG_HIDE_NAVIGATION | View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY);
        setContentView(view);
    }

    @Override protected void onResume() { super.onResume(); visible = true; load(); }
    @Override protected void onPause() { super.onPause(); visible = false; ui.removeCallbacksAndMessages(null); }

    @Override public boolean onKeyDown(int code, KeyEvent e) {
        if (code == KeyEvent.KEYCODE_DPAD_CENTER || code == KeyEvent.KEYCODE_ENTER) { load(); return true; }
        return super.onKeyDown(code, e);
    }

    private void load() {
        new Thread(() -> {
            JSONObject a = null;
            try {
                HttpURLConnection c = (HttpURLConnection) new URL("http://127.0.0.1:8301/access").openConnection();
                c.setConnectTimeout(1500); c.setReadTimeout(2500);
                try (InputStream in = c.getInputStream()) {
                    ByteArrayOutputStream out = new ByteArrayOutputStream();
                    byte[] buf = new byte[4096]; int n;
                    while ((n = in.read(buf)) > 0) out.write(buf, 0, n);
                    a = new JSONObject(out.toString("UTF-8"));
                }
            } catch (Exception ignored) { }
            final JSONObject got = a;
            ui.post(() -> show(got));
        }).start();
    }

    private void show(JSONObject a) {
        if (a == null) {
            view.set(null, started ? "Ligando o servidor…" : "O servidor não respondeu", "Tentando de novo em alguns segundos");
            if (!started) {
                started = true;
                try { startForegroundService(new Intent(this, AgentService.class)); } catch (Exception ignored) { }
            }
            if (visible) ui.postDelayed(this::load, 3000);
            return;
        }
        String alt = a.optString("alt", "");
        String line = a.optString("host") + "  ·  porta " + a.optString("port");
        view.set(a.optString("qr").split(","), a.optString("link"), alt.isEmpty() ? line : line + "   ou   " + alt);
    }

    static class AccessView extends View {
        private String[] rows;
        private String title = "", sub = "";
        private final Paint p = new Paint(Paint.ANTI_ALIAS_FLAG);

        AccessView(Context c) { super(c); }

        void set(String[] rows, String title, String sub) { this.rows = rows; this.title = title; this.sub = sub; invalidate(); }

        @Override protected void onDraw(Canvas c) {
            int w = getWidth(), h = getHeight();
            c.drawColor(Color.rgb(18, 18, 22));
            p.setTextAlign(Paint.Align.CENTER);
            float y;
            if (rows != null && rows.length > 0) {
                int n = rows.length, quiet = 3, side = (int) (h * 0.6f);
                int cell = Math.max(1, side / (n + quiet * 2));
                side = cell * (n + quiet * 2);
                int left = (w - side) / 2, top = (int) (h * 0.07f);
                p.setColor(Color.WHITE);
                c.drawRect(left, top, left + side, top + side, p);
                p.setColor(Color.BLACK);
                for (int r = 0; r < n; r++) {
                    String row = rows[r];
                    for (int x = 0; x < row.length(); x++) {
                        if (row.charAt(x) == '1') {
                            int px = left + (x + quiet) * cell, py = top + (r + quiet) * cell;
                            c.drawRect(px, py, px + cell, py + cell, p);
                        }
                    }
                }
                y = top + side + h * 0.09f;
            } else {
                y = h * 0.45f;
            }
            p.setColor(Color.rgb(206, 203, 246));
            p.setTypeface(Typeface.create(Typeface.MONOSPACE, Typeface.BOLD));
            p.setTextSize(h * 0.065f);
            c.drawText(title, w / 2f, y, p);
            p.setTypeface(Typeface.DEFAULT);
            p.setColor(Color.rgb(170, 170, 180));
            p.setTextSize(h * 0.04f);
            c.drawText(sub, w / 2f, y + h * 0.075f, p);
            p.setTextSize(h * 0.028f);
            p.setColor(Color.rgb(110, 110, 120));
            c.drawText("Escaneie com o celular para abrir o painel  ·  OK atualiza", w / 2f, h - h * 0.04f, p);
        }
    }
}
