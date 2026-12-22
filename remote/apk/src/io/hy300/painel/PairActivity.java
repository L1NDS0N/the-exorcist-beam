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
import android.view.View;
import android.view.WindowManager;

/** Mostra o QR (matriz vinda do agente) e o codigo de 6 digitos; fecha sozinha. */
public class PairActivity extends Activity {
    private final Handler handler = new Handler();
    private final Runnable closer = this::finish;
    private QrView view;

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        view = new QrView(this);
        setContentView(view);
        apply(getIntent());
    }

    @Override protected void onNewIntent(Intent i) { super.onNewIntent(i); apply(i); }

    private void apply(Intent i) {
        if (i.getBooleanExtra("close", false)) { finish(); return; }
        String qr = i.getStringExtra("qr");
        if (qr == null) { finish(); return; }
        view.rows = qr.split(",");
        view.code = i.getStringExtra("code");
        view.host = i.getStringExtra("host");
        view.caption = i.getStringExtra("caption"); // texto proprio (QR do ADB sem fio, #7)
        view.invalidate();
        handler.removeCallbacks(closer);
        handler.postDelayed(closer, i.getIntExtra("ttl", 120) * 1000L);
    }

    @Override protected void onDestroy() { handler.removeCallbacks(closer); super.onDestroy(); }

    static class QrView extends View {
        String[] rows = new String[0];
        String code = "", host = "", caption = null;
        private final Paint p = new Paint(Paint.ANTI_ALIAS_FLAG);

        QrView(Context c) { super(c); }

        @Override protected void onDraw(Canvas c) {
            int w = getWidth(), h = getHeight();
            c.drawColor(Color.rgb(18, 18, 22));
            int n = rows.length;
            if (n == 0) return;
            int quiet = 4, side = (int) (h * 0.62f);
            int cell = Math.max(1, side / (n + quiet * 2));
            side = cell * (n + quiet * 2);
            int left = (w - side) / 2, top = (int) (h * 0.06f);
            p.setColor(Color.WHITE);
            c.drawRect(left, top, left + side, top + side, p);
            p.setColor(Color.BLACK);
            for (int y = 0; y < n; y++) {
                String r = rows[y];
                for (int x = 0; x < r.length(); x++) {
                    if (r.charAt(x) == '1') {
                        int px = left + (x + quiet) * cell, py = top + (y + quiet) * cell;
                        c.drawRect(px, py, px + cell, py + cell, p);
                    }
                }
            }
            p.setTextAlign(Paint.Align.CENTER);
            p.setColor(Color.rgb(206, 203, 246));
            p.setTypeface(Typeface.MONOSPACE);
            p.setTextSize(h * 0.09f);
            String spaced = code == null ? "" : code.replaceAll("(.)", "$1 ").trim();
            c.drawText(spaced, w / 2f, top + side + h * 0.12f, p);
            p.setTypeface(Typeface.DEFAULT);
            p.setColor(Color.rgb(160, 160, 170));
            p.setTextSize(h * 0.035f);
            c.drawText(caption != null ? caption : "Escaneie com o celular ou digite o código no painel  ·  " + host, w / 2f, top + side + h * 0.19f, p);
        }
    }
}
