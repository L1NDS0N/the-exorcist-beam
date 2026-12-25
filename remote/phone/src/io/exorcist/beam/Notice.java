package io.exorcist.beam;

import android.app.Activity;
import android.graphics.Typeface;
import android.graphics.drawable.GradientDrawable;
import android.os.Handler;
import android.os.Looper;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.widget.FrameLayout;
import android.widget.LinearLayout;
import android.widget.TextView;

/**
 * Mensagens bem visiveis (pedido do usuario: o subtitulo cinza era sutil demais).
 * - Erro: caixa vermelha logo abaixo do card/campo que gerou o erro ({@link #inline}).
 * - Aviso/status: faixa ambar fixa no rodape, com fechar, some sozinha ({@link #warn}).
 * - Sucesso: mesma faixa em verde, curta ({@link #ok}).
 * Tudo anunciado ao leitor de tela.
 */
final class Notice {
    static final int RED = 0xffE24B4A, AMBER = 0xffEF9F27, AMBER_TEXT = 0xff412402, GREEN = 0xff639922;

    private final Activity a;
    private final Handler ui = new Handler(Looper.getMainLooper());
    private FrameLayout host;
    private LinearLayout bar;

    Notice(Activity a) { this.a = a; }

    private int dp(int v) { return (int) (v * a.getResources().getDisplayMetrics().density); }

    /** Envolve o conteudo num FrameLayout para a faixa do rodape ficar por cima. */
    View wrap(View content) {
        host = new FrameLayout(a);
        host.setFitsSystemWindows(true); // alvo Android 15+: a tela vai ate atras das barras do sistema
        host.addView(content, new FrameLayout.LayoutParams(-1, -1));
        return host;
    }

    /** Caixa de erro (vermelha, com icone) para colocar logo abaixo do item que falhou. Comeca escondida. */
    TextView inline() {
        TextView t = new TextView(a);
        t.setTextColor(0xffffc9c8);
        t.setTextSize(14);
        t.setPadding(dp(12), dp(10), dp(12), dp(10));
        GradientDrawable g = new GradientDrawable();
        g.setColor(0x26E24B4A); // ~15%
        g.setStroke(dp(1), RED);
        g.setCornerRadius(dp(12));
        t.setBackground(g);
        t.setCompoundDrawablePadding(dp(8));
        t.setVisibility(View.GONE);
        t.setAccessibilityLiveRegion(View.ACCESSIBILITY_LIVE_REGION_ASSERTIVE);
        return t;
    }

    static void show(TextView box, String msg) {
        if (msg == null || msg.isEmpty()) { box.setVisibility(View.GONE); return; }
        box.setText("\u26A0  " + msg);
        box.setVisibility(View.VISIBLE);
        box.announceForAccessibility(msg);
    }

    static void hide(TextView box) { if (box != null) box.setVisibility(View.GONE); }

    void warn(String msg) { banner(msg, AMBER, AMBER_TEXT, "\u26A0", 6000); }

    void ok(String msg) { banner(msg, GREEN, 0xffffffff, "\u2713", 2500); }

    void error(String msg) { banner(msg, RED, 0xffffffff, "\u26A0", 7000); }

    private void banner(String msg, int bg, int fg, String icon, long ms) {
        if (host == null) return;
        ui.removeCallbacksAndMessages(null);
        if (bar != null) host.removeView(bar);
        bar = new LinearLayout(a);
        bar.setGravity(Gravity.CENTER_VERTICAL);
        bar.setPadding(dp(14), dp(10), dp(6), dp(10));
        GradientDrawable g = new GradientDrawable();
        g.setColor(bg);
        g.setCornerRadius(dp(14));
        bar.setBackground(g);
        bar.setElevation(dp(6));
        TextView ic = new TextView(a);
        ic.setText(icon);
        ic.setTextColor(fg);
        ic.setTextSize(18);
        ic.setPadding(0, 0, dp(10), 0);
        ic.setImportantForAccessibility(View.IMPORTANT_FOR_ACCESSIBILITY_NO);
        bar.addView(ic);
        TextView t = new TextView(a);
        t.setText(msg);
        t.setTextColor(fg);
        t.setTextSize(14);
        t.setTypeface(Typeface.DEFAULT_BOLD);
        bar.addView(t, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1));
        TextView x = new TextView(a);
        x.setText("\u2715");
        x.setTextColor(fg);
        x.setTextSize(18);
        x.setGravity(Gravity.CENTER);
        x.setContentDescription("Fechar aviso");
        x.setClickable(true);
        x.setFocusable(true);
        x.setOnClickListener(v -> dismiss());
        bar.addView(x, new LinearLayout.LayoutParams(dp(44), dp(44)));
        FrameLayout.LayoutParams lp = new FrameLayout.LayoutParams(-1, -2, Gravity.BOTTOM);
        lp.leftMargin = lp.rightMargin = lp.bottomMargin = dp(12);
        host.addView(bar, lp);
        bar.setTranslationY(dp(80));
        bar.animate().translationY(0).setDuration(180).start();
        bar.announceForAccessibility(msg);
        ui.postDelayed(this::dismiss, ms);
    }

    void dismiss() {
        final View b = bar;
        if (b == null) return;
        bar = null;
        b.animate().translationY(dp(80)).alpha(0f).setDuration(150).withEndAction(() -> host.removeView(b)).start();
    }
}
