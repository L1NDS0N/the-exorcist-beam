package io.hy300.painel;

import android.app.Activity;
import android.content.Intent;
import android.graphics.Color;
import android.graphics.drawable.GradientDrawable;
import android.graphics.drawable.StateListDrawable;
import android.os.Bundle;
import android.os.Handler;
import android.util.TypedValue;
import android.view.Gravity;
import android.view.View;
import android.view.WindowManager;
import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.graphics.Outline;
import android.view.ViewOutlineProvider;
import android.widget.ImageView;
import android.widget.Button;
import android.widget.CheckBox;
import android.widget.FrameLayout;
import android.widget.LinearLayout;
import android.widget.TextView;

import java.io.File;
import java.io.FileOutputStream;

/**
 * Aviso na tela (timer de luz, superaquecimento). O agente abre com `am start` e le a
 * resposta em <externalFiles>/alert-<id>.json: {"button":indice|-1,"checked":bool}.
 * O primeiro botao recebe o foco do controle remoto. Sem resposta no prazo: button = -1.
 */
public class AlertActivity extends Activity {
    private final Handler handler = new Handler();
    private String id;
    private int left;
    private boolean answered;
    private TextView countdown;
    private CheckBox check;

    private final Runnable tick = new Runnable() {
        @Override public void run() {
            if (answered) return;
            if (--left <= 0) { answer(-1); return; }
            countdown.setText(left + " s");
            handler.postDelayed(this, 1000);
        }
    };

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        show(getIntent());
    }

    @Override protected void onNewIntent(Intent i) { super.onNewIntent(i); show(i); }

    private int dp(float v) {
        return (int) TypedValue.applyDimension(TypedValue.COMPLEX_UNIT_DIP, v, getResources().getDisplayMetrics());
    }

    private GradientDrawable round(int color, float r) {
        GradientDrawable g = new GradientDrawable();
        g.setColor(color);
        g.setCornerRadius(dp(r));
        return g;
    }

    /** Fundo com destaque claro quando o botao/caixa recebe o foco do controle. */
    private StateListDrawable focusable(int color) {
        GradientDrawable on = round(color, 12);
        on.setStroke(dp(3), Color.WHITE);
        StateListDrawable s = new StateListDrawable();
        s.addState(new int[]{android.R.attr.state_focused}, on);
        s.addState(new int[]{android.R.attr.state_pressed}, on);
        s.addState(new int[]{}, round(color, 12));
        return s;
    }

    private void show(Intent in) {
        if (!answered && id != null) answer(-1); // aviso anterior substituido
        answered = false;
        handler.removeCallbacks(tick);
        id = in.getStringExtra("id");
        if (id == null || !id.matches("[A-Za-z0-9]+")) { finish(); return; }
        left = Math.max(5, in.getIntExtra("ttl", 60));

        LinearLayout card = new LinearLayout(this);
        card.setOrientation(LinearLayout.VERTICAL);
        card.setPadding(dp(28), dp(24), dp(28), dp(20));
        card.setBackground(round(Color.rgb(27, 27, 33), 18));

        String img = in.getStringExtra("img");
        if (img != null) {
            Bitmap bm = BitmapFactory.decodeFile(img);
            if (bm != null) {
                ImageView iv = new ImageView(this);
                iv.setImageBitmap(bm);
                iv.setScaleType(ImageView.ScaleType.CENTER_CROP);
                iv.setOutlineProvider(new ViewOutlineProvider() {
                    @Override public void getOutline(View v, Outline o) { o.setOval(0, 0, v.getWidth(), v.getHeight()); }
                });
                iv.setClipToOutline(true);
                LinearLayout.LayoutParams ip = new LinearLayout.LayoutParams(dp(150), dp(150));
                ip.gravity = Gravity.CENTER_HORIZONTAL;
                ip.bottomMargin = dp(14);
                card.addView(iv, ip);
            }
        }

        TextView title = new TextView(this);
        title.setText(in.getStringExtra("title"));
        title.setTextColor(Color.rgb(250, 238, 218));
        title.setTextSize(24);
        card.addView(title);

        TextView msg = new TextView(this);
        msg.setText(in.getStringExtra("msg"));
        msg.setTextColor(Color.rgb(220, 220, 226));
        msg.setTextSize(17);
        msg.setLineSpacing(0, 1.2f);
        msg.setPadding(0, dp(12), 0, dp(12));
        card.addView(msg);

        String checkText = in.getStringExtra("check");
        check = null;
        if (checkText != null && !checkText.isEmpty()) {
            check = new CheckBox(this);
            check.setText(checkText);
            check.setTextColor(Color.rgb(200, 200, 210));
            check.setTextSize(16);
            check.setBackground(focusable(Color.TRANSPARENT));
            check.setPadding(dp(4), dp(6), dp(12), dp(6));
            card.addView(check);
        }

        LinearLayout row = new LinearLayout(this);
        row.setGravity(Gravity.CENTER_VERTICAL);
        row.setPadding(0, dp(14), 0, 0);
        countdown = new TextView(this);
        countdown.setTextColor(Color.rgb(139, 139, 147));
        countdown.setTextSize(15);
        countdown.setText(left + " s");
        row.addView(countdown, new LinearLayout.LayoutParams(0, -2, 1));

        String[] labels = in.getStringExtra("buttons") == null ? new String[]{"OK"} : in.getStringExtra("buttons").split("\\|");
        Button first = null;
        for (int i = 0; i < labels.length; i++) {
            final int idx = i;
            Button bt = new Button(this);
            bt.setText(labels[i]);
            bt.setAllCaps(false);
            bt.setTextSize(17);
            bt.setTextColor(i == 0 ? Color.rgb(38, 33, 92) : Color.WHITE);
            bt.setBackground(focusable(i == 0 ? Color.rgb(206, 203, 246) : Color.rgb(46, 46, 56)));
            bt.setFocusable(true);
            bt.setPadding(dp(22), dp(10), dp(22), dp(10));
            bt.setOnClickListener(v -> answer(idx));
            LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(-2, -2);
            lp.leftMargin = dp(10);
            row.addView(bt, lp);
            if (first == null) first = bt;
        }
        card.addView(row);

        FrameLayout root = new FrameLayout(this);
        root.setBackgroundColor(Color.argb(170, 0, 0, 0));
        FrameLayout.LayoutParams clp = new FrameLayout.LayoutParams(dp(560), -2, Gravity.CENTER);
        root.addView(card, clp);
        setContentView(root);
        if (first != null) first.requestFocus();
        handler.postDelayed(tick, 1000);
    }

    @Override public void onBackPressed() { answer(0); }

    private void answer(int button) {
        if (answered) return;
        answered = true;
        handler.removeCallbacks(tick);
        boolean checked = check != null && check.isChecked();
        try {
            File dir = getExternalFilesDir(null);
            if (dir != null) {
                File tmp = new File(dir, "alert-" + id + ".tmp");
                FileOutputStream o = new FileOutputStream(tmp);
                o.write(("{\"button\":" + button + ",\"checked\":" + checked + "}").getBytes("UTF-8"));
                o.close();
                tmp.renameTo(new File(dir, "alert-" + id + ".json"));
            }
        } catch (Exception ignored) { }
        finish();
    }

    @Override protected void onDestroy() { handler.removeCallbacks(tick); super.onDestroy(); }
}
