package io.hy300.painel;

import android.content.Context;
import android.content.Intent;
import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.graphics.Color;
import android.graphics.Outline;
import android.graphics.ImageDecoder;
import android.graphics.drawable.AnimatedImageDrawable;
import android.graphics.drawable.Drawable;
import android.graphics.drawable.GradientDrawable;
import android.graphics.drawable.StateListDrawable;
import android.media.AudioAttributes;
import android.media.MediaPlayer;
import android.os.Build;
import android.os.Handler;
import android.util.TypedValue;
import android.view.Gravity;
import android.view.View;
import android.view.ViewOutlineProvider;
import android.widget.Button;
import android.widget.CheckBox;
import android.widget.FrameLayout;
import android.widget.ImageView;
import android.widget.LinearLayout;
import android.widget.TextView;

import java.io.File;
import java.io.FileOutputStream;
import java.nio.ByteBuffer;
import java.nio.file.Files;

/**
 * Cartao de aviso compartilhado por AlertActivity (tela propria) e AlertService (sobreposicao).
 * Monta a view a partir dos extras, conta o prazo e grava a resposta em
 * <externalFiles>/alert-<id>.json: {"button":indice|-1,"checked":bool}.
 */
final class AlertCard {
    interface Done { void done(); }

    private final Context ctx;
    private final Done onDone;
    private final Handler handler = new Handler();
    String id;
    private int left;
    private boolean answered = true;
    private TextView countdown;
    private CheckBox check;
    Button first;
    private MediaPlayer player;
    private boolean timed;
    private final Runnable hush = this::stopSound;

    private final Runnable tick = new Runnable() {
        @Override public void run() {
            if (answered) return;
            if (--left <= 0) { answer(-1); return; }
            countdown.setText(left + " s");
            handler.postDelayed(this, 1000);
        }
    };

    AlertCard(Context ctx, Done onDone) { this.ctx = ctx; this.onDone = onDone; }

    static boolean valid(Intent in) {
        String id = in == null ? null : in.getStringExtra("id");
        return id != null && id.matches("[A-Za-z0-9]+");
    }

    private int dp(float v) {
        return (int) TypedValue.applyDimension(TypedValue.COMPLEX_UNIT_DIP, v, ctx.getResources().getDisplayMetrics());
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

    /** Substitui o aviso anterior (sem resposta = -1) e monta o novo. O chamador valida o intent. */
    FrameLayout build(Intent in) {
        if (!answered) write(-1);
        answered = false;
        handler.removeCallbacks(tick);
        id = in.getStringExtra("id");
        int ttl = in.getIntExtra("ttl", 60);
        timed = ttl > 0; // 0 = fica ate OK/Voltar ou o painel fechar (#57)
        left = Math.max(5, ttl);
        stopSound();

        LinearLayout card = new LinearLayout(ctx);
        card.setOrientation(LinearLayout.VERTICAL);
        card.setPadding(dp(28), dp(24), dp(28), dp(20));
        card.setBackground(round(Color.rgb(27, 27, 33), 18));

        String img = in.getStringExtra("img");
        if (img != null) {
            Bitmap bm = BitmapFactory.decodeFile(img);
            if (bm != null) {
                ImageView iv = new ImageView(ctx);
                iv.setImageBitmap(bm);
                boolean square = in.getBooleanExtra("square", false); // QR: sem recorte, fundo branco
                int side = dp(square ? 220 : 150);
                if (square) {
                    iv.setScaleType(ImageView.ScaleType.FIT_CENTER);
                    iv.setPadding(dp(8), dp(8), dp(8), dp(8));
                    iv.setBackground(round(Color.WHITE, 8));
                } else {
                    iv.setScaleType(ImageView.ScaleType.CENTER_CROP);
                    iv.setOutlineProvider(new ViewOutlineProvider() {
                        @Override public void getOutline(View v, Outline o) { o.setOval(0, 0, v.getWidth(), v.getHeight()); }
                    });
                    iv.setClipToOutline(true);
                }
                LinearLayout.LayoutParams ip = new LinearLayout.LayoutParams(side, side);
                ip.gravity = Gravity.CENTER_HORIZONTAL;
                ip.bottomMargin = dp(14);
                card.addView(iv, ip);
            }
        }

        String anim = in.getStringExtra("anim"); // imagem/meme do painel (#57): grande, animada se for WebP/GIF
        Drawable d = anim == null ? null : decode(anim);
        if (d != null) {
            ImageView iv = new ImageView(ctx);
            iv.setImageDrawable(d);
            iv.setScaleType(ImageView.ScaleType.FIT_CENTER);
            LinearLayout.LayoutParams ip = new LinearLayout.LayoutParams(-1, dp(260));
            ip.bottomMargin = dp(14);
            card.addView(iv, ip);
            if (Build.VERSION.SDK_INT >= 28 && d instanceof AnimatedImageDrawable) ((AnimatedImageDrawable) d).start();
        }
        String sound = in.getStringExtra("sound");
        if (sound != null && (sound.startsWith("https://") || LocalMedia.is(sound))) playSound(sound);

        TextView title = new TextView(ctx);
        title.setText(in.getStringExtra("title"));
        title.setTextColor(Color.rgb(250, 238, 218));
        title.setTextSize(24);
        card.addView(title);

        TextView msg = new TextView(ctx);
        msg.setText(in.getStringExtra("msg"));
        msg.setTextColor(Color.rgb(220, 220, 226));
        msg.setTextSize(in.getBooleanExtra("big", false) ? 32 : 17);
        msg.setLineSpacing(0, 1.2f);
        msg.setPadding(0, dp(12), 0, dp(12));
        card.addView(msg);

        String checkText = in.getStringExtra("check");
        check = null;
        if (checkText != null && !checkText.isEmpty()) {
            check = new CheckBox(ctx);
            check.setText(checkText);
            check.setTextColor(Color.rgb(200, 200, 210));
            check.setTextSize(16);
            check.setBackground(focusable(Color.TRANSPARENT));
            check.setPadding(dp(4), dp(6), dp(12), dp(6));
            card.addView(check);
        }

        LinearLayout row = new LinearLayout(ctx);
        row.setGravity(Gravity.CENTER_VERTICAL);
        row.setPadding(0, dp(14), 0, 0);
        countdown = new TextView(ctx);
        countdown.setTextColor(Color.rgb(139, 139, 147));
        countdown.setTextSize(15);
        countdown.setText(timed ? left + " s" : "");
        row.addView(countdown, new LinearLayout.LayoutParams(0, -2, 1));

        String[] labels = in.getStringExtra("buttons") == null ? new String[]{"OK"} : in.getStringExtra("buttons").split("\\|");
        first = null;
        for (int i = 0; i < labels.length; i++) {
            final int idx = i;
            Button bt = new Button(ctx);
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

        FrameLayout root = new FrameLayout(ctx);
        root.setBackgroundColor(Color.argb(170, 0, 0, 0));
        root.addView(card, new FrameLayout.LayoutParams(dp(560), -2, Gravity.CENTER));
        if (timed) handler.postDelayed(tick, 1000);
        return root;
    }

    void answer(int button) {
        if (answered) return;
        write(button);
        onDone.done();
    }

    private void write(int button) {
        answered = true;
        handler.removeCallbacks(tick);
        stopSound();
        boolean checked = check != null && check.isChecked();
        try {
            File dir = ctx.getExternalFilesDir(null);
            if (dir != null && id != null && !id.startsWith("msg")) { // popup do painel (#57): ninguem le a resposta
                File tmp = new File(dir, "alert-" + id + ".tmp");
                FileOutputStream o = new FileOutputStream(tmp);
                o.write(("{\"button\":" + button + ",\"checked\":" + checked + "}").getBytes("UTF-8"));
                o.close();
                tmp.renameTo(new File(dir, "alert-" + id + ".json"));
            }
        } catch (Exception ignored) { }
    }

    void stop() { handler.removeCallbacks(tick); stopSound(); }

    /** Fechado pelo agente: sem gravar resposta. */
    void silence() { answered = true; stop(); }

    /** Le o arquivo inteiro (o agente pode sobrescrever com a proxima mensagem). */
    private Drawable decode(String path) {
        try {
            byte[] b = LocalMedia.is(path) ? LocalMedia.bytes(path) : Files.readAllBytes(new File(path).toPath());
            if (Build.VERSION.SDK_INT >= 28) return ImageDecoder.decodeDrawable(ImageDecoder.createSource(ByteBuffer.wrap(b)));
            Bitmap bm = BitmapFactory.decodeByteArray(b, 0, b.length);
            return bm == null ? null : new android.graphics.drawable.BitmapDrawable(ctx.getResources(), bm);
        } catch (Exception e) { return null; }
    }

    /** Som de meme (#57): direto da URL, volume moderado, no maximo 8 s. */
    private void playSound(String url) {
        try {
            MediaPlayer p = new MediaPlayer();
            p.setAudioAttributes(new AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_NOTIFICATION_EVENT)
                    .setContentType(AudioAttributes.CONTENT_TYPE_SONIFICATION).build());
            p.setDataSource(url);
            p.setVolume(0.5f, 0.5f);
            p.setOnPreparedListener(MediaPlayer::start);
            p.setOnCompletionListener(x -> stopSound());
            p.setOnErrorListener((x, w, e) -> { stopSound(); return true; });
            player = p;
            p.prepareAsync();
            handler.postDelayed(hush, LocalMedia.is(url) ? 15500 : 8000); // o do aparelho ja vem cortado em 15 s
        } catch (Exception e) { stopSound(); }
    }

    private void stopSound() {
        handler.removeCallbacks(hush);
        if (player != null) { try { player.release(); } catch (RuntimeException ignored) { } player = null; }
    }
}
