package io.hy300.painel;

import android.content.Context;
import android.content.Intent;
import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.graphics.ImageDecoder;
import android.graphics.PixelFormat;
import android.graphics.drawable.AnimatedImageDrawable;
import android.graphics.drawable.Drawable;
import android.graphics.drawable.GradientDrawable;
import android.media.AudioAttributes;
import android.media.MediaPlayer;
import android.os.Build;
import android.os.Handler;
import android.os.Looper;
import android.text.TextUtils;
import android.view.Gravity;
import android.view.View;
import android.view.WindowManager;
import android.widget.ImageView;
import android.widget.LinearLayout;
import android.widget.TextView;

import java.io.File;
import java.nio.ByteBuffer;
import java.nio.file.Files;
import java.util.ArrayList;
import java.util.List;

/**
 * Aviso discreto (style=toast): cartao pequeno no canto superior direito, semitransparente, que some
 * sozinho. A janela nao recebe foco nem toque (FLAG_NOT_FOCUSABLE|FLAG_NOT_TOUCHABLE): o controle
 * continua mandando no app de baixo. Empilha ate 3 e junta repetidos (renova o tempo).
 */
class ToastStack {
    private static final int MAX = 3;
    private final Context ctx;
    private final WindowManager wm;
    private final Runnable onEmpty;
    private final Handler handler = new Handler(Looper.getMainLooper());
    private final List<Item> items = new ArrayList<>();
    private LinearLayout box;
    private MediaPlayer player;

    private static class Item { String id, key; View view; Runnable gone; }

    ToastStack(Context ctx, WindowManager wm, Runnable onEmpty) { this.ctx = ctx; this.wm = wm; this.onEmpty = onEmpty; }

    boolean empty() { return items.isEmpty(); }

    /** Devolve false se nao deu para abrir a janela (o chamador cai no modal). */
    boolean show(Intent in) {
        String id = in.getStringExtra("id");
        String title = in.getStringExtra("title");
        String msg = in.getStringExtra("msg");
        String key = title + "\n" + msg + "\n" + in.getStringExtra("anim");
        int ttl = Math.max(2, Math.min(10, in.getIntExtra("ttl", 4)));
        if (!ensureWindow()) return false;
        for (Item it : items) {
            if (it.key.equals(key)) { // repetido: so renova o tempo
                handler.removeCallbacks(it.gone);
                handler.postDelayed(it.gone, ttl * 1000L);
                return true;
            }
        }
        while (items.size() >= MAX) remove(items.get(0));
        Item it = new Item();
        it.id = id; it.key = key;
        it.view = card(title, msg, in.getStringExtra("anim"));
        it.gone = () -> remove(it);
        items.add(it);
        box.addView(it.view);
        it.view.setAlpha(0f);
        it.view.setTranslationX(dp(40));
        it.view.animate().alpha(1f).translationX(0).setDuration(250).start();
        handler.postDelayed(it.gone, ttl * 1000L);
        String sound = in.getStringExtra("sound");
        if (sound != null && (sound.startsWith("https://") || LocalMedia.is(sound))) playSound(sound);
        return true;
    }

    /** Fechado pelo agente (ex.: botao Fechar do painel). */
    boolean dismiss(String id) {
        for (Item it : new ArrayList<>(items)) if (it.id != null && it.id.equals(id)) { remove(it); return true; }
        return false;
    }

    void stop() {
        handler.removeCallbacksAndMessages(null);
        stopSound();
        items.clear();
        if (box != null) { try { wm.removeView(box); } catch (RuntimeException ignored) { } box = null; }
    }

    private void remove(Item it) {
        if (!items.remove(it)) return;
        handler.removeCallbacks(it.gone);
        View v = it.view;
        v.animate().alpha(0f).translationX(dp(40)).setDuration(200).withEndAction(() -> {
            if (box != null) box.removeView(v);
            if (items.isEmpty()) { stop(); onEmpty.run(); }
        }).start();
    }

    private boolean ensureWindow() {
        if (box != null) return true;
        box = new LinearLayout(ctx);
        box.setOrientation(LinearLayout.VERTICAL);
        WindowManager.LayoutParams lp = new WindowManager.LayoutParams(
                WindowManager.LayoutParams.WRAP_CONTENT, WindowManager.LayoutParams.WRAP_CONTENT,
                Build.VERSION.SDK_INT >= 26 ? WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY
                        : WindowManager.LayoutParams.TYPE_PHONE,
                WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE | WindowManager.LayoutParams.FLAG_NOT_TOUCHABLE
                        | WindowManager.LayoutParams.FLAG_LAYOUT_IN_SCREEN,
                PixelFormat.TRANSLUCENT);
        lp.gravity = Gravity.TOP | Gravity.END;
        lp.x = dp(24); lp.y = dp(24);
        try { wm.addView(box, lp); return true; }
        catch (RuntimeException e) { box = null; return false; }
    }

    private View card(String title, String msg, String anim) {
        LinearLayout row = new LinearLayout(ctx);
        row.setOrientation(LinearLayout.HORIZONTAL);
        row.setGravity(Gravity.CENTER_VERTICAL);
        row.setPadding(dp(14), dp(10), dp(16), dp(10));
        GradientDrawable bg = new GradientDrawable();
        bg.setColor(0xD9141820);
        bg.setCornerRadius(dp(14));
        bg.setStroke(dp(1), 0x33FFFFFF);
        row.setBackground(bg);
        LinearLayout.LayoutParams rp = new LinearLayout.LayoutParams(dp(360), -2);
        rp.bottomMargin = dp(8);
        row.setLayoutParams(rp);

        ImageView icon = new ImageView(ctx);
        Drawable d = anim == null ? null : decode(anim);
        if (d != null) {
            icon.setImageDrawable(d);
            if (Build.VERSION.SDK_INT >= 28 && d instanceof AnimatedImageDrawable) ((AnimatedImageDrawable) d).start();
        } else {
            icon.setImageResource(android.R.drawable.ic_dialog_info);
            icon.setColorFilter(0xFF8AB4F8);
        }
        icon.setScaleType(ImageView.ScaleType.FIT_CENTER);
        int s = d != null ? dp(44) : dp(26);
        LinearLayout.LayoutParams ip = new LinearLayout.LayoutParams(s, s);
        ip.rightMargin = dp(12);
        row.addView(icon, ip);

        LinearLayout col = new LinearLayout(ctx);
        col.setOrientation(LinearLayout.VERTICAL);
        TextView t = new TextView(ctx);
        t.setText(title == null ? "" : title);
        t.setTextColor(0xFFFFFFFF);
        t.setTextSize(15);
        t.setTypeface(t.getTypeface(), android.graphics.Typeface.BOLD);
        t.setSingleLine(true);
        t.setEllipsize(TextUtils.TruncateAt.END);
        col.addView(t);
        if (msg != null && !msg.isEmpty()) {
            TextView m = new TextView(ctx);
            m.setText(msg.replace('\n', ' '));
            m.setTextColor(0xCCFFFFFF);
            m.setTextSize(13);
            m.setSingleLine(true);
            m.setEllipsize(TextUtils.TruncateAt.END);
            col.addView(m);
        }
        row.addView(col, new LinearLayout.LayoutParams(0, -2, 1f));
        return row;
    }

    private Drawable decode(String path) {
        try {
            byte[] b = LocalMedia.is(path) ? LocalMedia.bytes(path) : Files.readAllBytes(new File(path).toPath());
            if (Build.VERSION.SDK_INT >= 28) return ImageDecoder.decodeDrawable(ImageDecoder.createSource(ByteBuffer.wrap(b)));
            Bitmap bm = BitmapFactory.decodeByteArray(b, 0, b.length);
            return bm == null ? null : new android.graphics.drawable.BitmapDrawable(ctx.getResources(), bm);
        } catch (Exception e) { return null; }
    }

    private final Runnable hush = this::stopSound;

    private void playSound(String url) {
        stopSound();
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

    private int dp(int v) { return Math.round(v * ctx.getResources().getDisplayMetrics().density); }
}
