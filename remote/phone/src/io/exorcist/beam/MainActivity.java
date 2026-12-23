package io.exorcist.beam;

import android.app.Activity;
import android.content.ClipboardManager;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.res.ColorStateList;
import android.graphics.Typeface;
import android.net.Uri;
import android.net.nsd.NsdManager;
import android.net.nsd.NsdServiceInfo;
import android.net.wifi.WifiManager;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.text.InputType;
import android.view.Gravity;
import android.view.View;
import android.view.inputmethod.EditorInfo;
import android.view.inputmethod.InputMethodManager;
import android.widget.EditText;
import android.widget.HorizontalScrollView;
import android.widget.ImageView;
import android.widget.LinearLayout;
import android.widget.ProgressBar;
import android.widget.ScrollView;
import android.widget.TextView;

import java.net.Inet4Address;
import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.List;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * Tela inicial: acha o projetor na rede (mDNS _exorcistbeam._tcp, anunciado pelo hy300d) e abre o
 * painel dentro do app. Um so achado: entra direto. Varios: lista. Nenhum: digitar o endereco ou ler o QR.
 * Tambem recebe o link antigo exorcistbeam://espelhar do navegador e repassa ao painel.
 * Layout: acoes em cards com rolagem horizontal; o campo de endereco fica escondido ate tocar no card.
 */
public class MainActivity extends Activity {
    static final String TYPE = "_exorcistbeam._tcp.";
    private static final int REQ_QR = 7;
    private static final long WAIT_MS = 3500;
    private static final int BG = 0xff14141a, ACCENT = 0xff9d7bff;

    static final class Found { String name, base, sha, hash; }

    /** Projetor ja usado neste celular. */
    private boolean known(String base) {
        Uri u = Uri.parse(base);
        return base.equals(pref.getString("base", "")) || pref.getBoolean("ok:" + base, false)
                || getSharedPreferences("pins", MODE_PRIVATE).contains(u.getHost() + ":" + u.getPort());
    }

    private final Handler ui = new Handler(Looper.getMainLooper());
    private final List<Found> found = new ArrayList<>();
    private final ArrayDeque<NsdServiceInfo> toResolve = new ArrayDeque<>();
    private boolean resolving, auto, searching;
    private NsdManager nsd;
    private NsdManager.DiscoveryListener disc;
    private WifiManager.MulticastLock lock;
    private LinearLayout list, form;
    private TextView status, actErr, addrErr;
    private Notice notice;
    private EditText addr;
    private SharedPreferences pref;

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        pref = getSharedPreferences("cfg", MODE_PRIVATE);
        notice = new Notice(this);
        if (forwardMirrorLink(getIntent())) return;
        auto = !getIntent().getBooleanExtra("pick", false);
        getWindow().setStatusBarColor(BG);
        getWindow().setNavigationBarColor(BG);
        int pad = dp(20);
        LinearLayout col = new LinearLayout(this);
        col.setOrientation(LinearLayout.VERTICAL);
        col.setPadding(0, pad, 0, pad);
        TextView title = text("The Exorcist Beam", 24, 0xffffffff);
        title.setTypeface(Typeface.DEFAULT_BOLD);
        title.setPadding(pad, 0, pad, 0);
        col.addView(title);
        status = text("", 15, 0xffa9a9b8);
        status.setPadding(pad, dp(6), pad, dp(14));
        col.addView(status);
        // acoes em cards com rolagem horizontal
        HorizontalScrollView hs = new HorizontalScrollView(this);
        hs.setHorizontalScrollBarEnabled(false);
        hs.setClipToPadding(false);
        hs.setPadding(pad - dp(5), 0, pad - dp(5), 0);
        LinearLayout acts = new LinearLayout(this);
        hs.addView(acts);
        col.addView(hs);
        actErr = notice.inline(); // erro dos cards de acao: logo abaixo deles
        LinearLayout.LayoutParams el = new LinearLayout.LayoutParams(-1, -2);
        el.leftMargin = el.rightMargin = pad;
        el.topMargin = dp(10);
        col.addView(actErr, el);
        acts.addView(action(R.drawable.ic_refresh, "Procurar\nde novo", v -> { auto = false; collapse(); startDiscovery(); }));
        acts.addView(action(R.drawable.ic_edit, "Digitar\nendereço", v -> { if (form.getVisibility() == View.VISIBLE) collapse(); else expand(); }));
        acts.addView(action(R.drawable.ic_paste, "Colar\nlink", v -> {
            ClipboardManager cm = getSystemService(ClipboardManager.class);
            CharSequence t = cm.hasPrimaryClip() && cm.getPrimaryClip().getItemCount() > 0 ? cm.getPrimaryClip().getItemAt(0).coerceToText(this) : null;
            if (t == null || parse(t.toString()) == null) { Notice.show(actErr, "Nenhum link do projetor na área de transferência."); return; }
            openTyped(t.toString());
        }));
        acts.addView(action(R.drawable.ic_qr, "Ler\nQR", v -> {
            Notice.hide(actErr);
            startActivityForResult(new Intent(this, QrActivity.class), REQ_QR); // leitor embutido (#69)
        }));
        if (IrPower.has(this)) acts.addView(action(R.drawable.ic_projector, "Ligar\nprojetor", v -> irPower(this, notice)));
        final String last = pref.getString("base", "");
        if (!last.isEmpty()) acts.addView(action(R.drawable.ic_cast, "Último\nprojetor", v -> openTyped(last)));
        // campo de endereco escondido: so abre pelo card "Digitar endereco"
        form = new LinearLayout(this);
        form.setGravity(Gravity.CENTER_VERTICAL);
        form.setPadding(pad, dp(14), pad, 0);
        form.setVisibility(View.GONE);
        addr = new EditText(this);
        addr.setHint("192.168.0.10:8300");
        addr.setHintTextColor(0xff6c6c7c);
        addr.setTextColor(0xffffffff);
        addr.setSingleLine(true);
        addr.setBackgroundResource(R.drawable.field);
        addr.setPadding(dp(14), 0, dp(14), 0);
        addr.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_URI);
        addr.setImeOptions(EditorInfo.IME_ACTION_GO);
        addr.setText(last.replaceFirst("^https://", ""));
        addr.setOnEditorActionListener((v, id, e) -> { openTyped(addr.getText().toString()); return true; });
        form.addView(addr, new LinearLayout.LayoutParams(0, dp(48), 1));
        TextView go = text("Abrir", 15, 0xffffffff);
        go.setTypeface(Typeface.DEFAULT_BOLD);
        go.setGravity(Gravity.CENTER);
        go.setBackgroundResource(R.drawable.btn);
        go.setFocusable(true);
        go.setClickable(true);
        go.setPadding(dp(18), 0, dp(18), 0);
        go.setOnClickListener(v -> openTyped(addr.getText().toString()));
        LinearLayout.LayoutParams gl = new LinearLayout.LayoutParams(LinearLayout.LayoutParams.WRAP_CONTENT, dp(48));
        gl.leftMargin = dp(10);
        form.addView(go, gl);
        col.addView(form);
        addrErr = notice.inline(); // endereco invalido: embaixo do campo
        LinearLayout.LayoutParams al = new LinearLayout.LayoutParams(-1, -2);
        al.leftMargin = al.rightMargin = pad;
        al.topMargin = dp(8);
        col.addView(addrErr, al);
        TextView h = text("PROJETORES NA REDE", 12, 0xff8b8b9c);
        h.setLetterSpacing(0.08f);
        h.setPadding(pad, dp(22), pad, dp(8));
        col.addView(h);
        list = new LinearLayout(this);
        list.setOrientation(LinearLayout.VERTICAL);
        list.setPadding(pad, 0, pad, 0);
        col.addView(list);
        ScrollView sv = new ScrollView(this);
        sv.setBackgroundColor(BG);
        sv.setFillViewport(true);
        sv.addView(col);
        setContentView(notice.wrap(sv));
        nsd = getSystemService(NsdManager.class);
    }

    @Override protected void onNewIntent(Intent i) { super.onNewIntent(i); forwardMirrorLink(i); }
    @Override protected void onStart() { super.onStart(); if (nsd != null) startDiscovery(); }
    @Override protected void onStop() { stopDiscovery(); super.onStop(); }
    @Override public void onBackPressed() { if (form != null && form.getVisibility() == View.VISIBLE) collapse(); else super.onBackPressed(); }

    /** Link do painel no navegador (exorcistbeam://espelhar?base=..&t=..): abre o painel ja espelhando. */
    private boolean forwardMirrorLink(Intent i) {
        Uri u = i == null ? null : i.getData();
        if (u == null || !"exorcistbeam".equals(u.getScheme())) return false;
        String b = u.getQueryParameter("base"), t = u.getQueryParameter("t");
        i.setData(null);
        if (b == null || t == null || !b.startsWith("https://") || !t.matches("[0-9a-f]{32}")) return false;
        final String to = parse(b); // so host e porta: nada de caminho vindo do link
        if (to == null) return false;
        if (known(to)) { mirrorOn(to, t); return true; }
        // qualquer pagina pode abrir este link: projetor desconhecido so com o ok da pessoa
        new android.app.AlertDialog.Builder(this)
            .setTitle("Espelhar em um projetor novo?")
            .setMessage("Um link pediu para mostrar a tela deste celular em " + to.replace("https://", "") + ".\n\nSó continue se você acabou de tocar em Espelhar no painel do seu projetor.")
            .setNegativeButton("Cancelar", (d, w) -> finish())
            .setPositiveButton("Continuar", (d, w) -> { pref.edit().putBoolean("ok:" + to, true).apply(); mirrorOn(to, t); })
            .setOnCancelListener(d -> finish())
            .show();
        return true;
    }

    private void mirrorOn(String base, String ticket) {
        startActivity(new Intent(this, PanelActivity.class).putExtra("base", base).putExtra("ticket", ticket));
        finish();
    }

    private void startDiscovery() {
        stopDiscovery();
        found.clear();
        toResolve.clear();
        resolving = false;
        status.setText("Procurando o projetor na rede Wi-Fi…");
        WifiManager wm = getApplicationContext().getSystemService(WifiManager.class);
        lock = wm.createMulticastLock("exorcist-descoberta");
        lock.setReferenceCounted(false);
        lock.acquire();
        disc = new NsdManager.DiscoveryListener() {
            @Override public void onStartDiscoveryFailed(String t, int e) { ui.post(() -> { searching = false; render(); status.setText(""); notice.warn("A busca na rede falhou (" + e + "). Digite o endereço."); releaseLock(); }); }
            @Override public void onStopDiscoveryFailed(String t, int e) { }
            @Override public void onDiscoveryStarted(String t) { }
            @Override public void onDiscoveryStopped(String t) { }
            @Override public void onServiceFound(NsdServiceInfo s) { ui.post(() -> { toResolve.add(s); next(); }); }
            @Override public void onServiceLost(NsdServiceInfo s) { }
        };
        searching = true;
        render();
        nsd.discoverServices(TYPE, NsdManager.PROTOCOL_DNS_SD, disc);
        ui.postDelayed(this::timeout, WAIT_MS);
    }

    private void stopDiscovery() {
        ui.removeCallbacksAndMessages(null);
        searching = false;
        if (disc != null) { try { nsd.stopServiceDiscovery(disc); } catch (RuntimeException ignored) { } disc = null; }
        releaseLock();
    }

    private void releaseLock() { if (lock != null && lock.isHeld()) lock.release(); lock = null; }

    // o NSD (antes do Android 14) resolve um servico por vez
    private void next() {
        if (resolving || toResolve.isEmpty()) return;
        resolving = true;
        nsd.resolveService(toResolve.poll(), new NsdManager.ResolveListener() {
            @Override public void onResolveFailed(NsdServiceInfo s, int e) { ui.post(() -> { resolving = false; next(); }); }
            @Override public void onServiceResolved(NsdServiceInfo s) { ui.post(() -> { resolving = false; add(s); next(); }); }
        });
    }

    private void add(NsdServiceInfo s) {
        if (s.getHost() == null) return;
        String h = s.getHost().getHostAddress();
        if (!(s.getHost() instanceof Inet4Address)) h = "[" + h.replaceAll("%.*", "") + "]";
        Found f = new Found();
        f.name = s.getServiceName();
        f.base = "https://" + h + ":" + s.getPort();
        for (Found o : found) if (o.base.equals(f.base)) return;
        found.add(f);
        render();
        if (auto && f.base.equals(pref.getString("base", ""))) open(f); // o ultimo usado: entra direto
    }

    private void timeout() {
        if (!searching) return;
        searching = false; // a busca segue em segundo plano; so some o spinner
        render();
        if (found.isEmpty()) { status.setText(""); notice.warn("Nenhum projetor achado. Mesma rede Wi-Fi? Digite o endereço ou leia o QR."); }
        else if (found.size() == 1 && auto) open(found.get(0));
        else status.setText("Escolha o projetor:");
    }

    private void render() {
        list.removeAllViews();
        for (final Found f : found) list.addView(row(f.name, f.base.replace("https://", ""), false, v -> open(f)));
        if (searching) list.addView(row("Procurando…", "mDNS na rede Wi-Fi", true, null));
        else if (found.isEmpty()) list.addView(row("Nenhum projetor", "Use Digitar endereço, Colar link ou Ler QR", false, null));
    }

    /** Card vertical de projetor: icone, nome e IP; spinner enquanto procura. */
    private View row(String name, String ip, boolean spin, View.OnClickListener click) {
        LinearLayout r = new LinearLayout(this);
        r.setGravity(Gravity.CENTER_VERTICAL);
        r.setBackgroundResource(R.drawable.card);
        r.setPadding(dp(14), dp(12), dp(14), dp(12));
        r.setMinimumHeight(dp(64));
        if (click != null) { r.setFocusable(true); r.setClickable(true); r.setOnClickListener(click); }
        else r.setAlpha(0.8f);
        View ic;
        if (spin) {
            ProgressBar pb = new ProgressBar(this);
            pb.setIndeterminateTintList(ColorStateList.valueOf(ACCENT));
            ic = pb;
        } else ic = icon(R.drawable.ic_projector);
        r.addView(ic, new LinearLayout.LayoutParams(dp(40), dp(40)));
        LinearLayout t = new LinearLayout(this);
        t.setOrientation(LinearLayout.VERTICAL);
        t.setPadding(dp(14), 0, 0, 0);
        TextView n = text(name, 16, 0xffffffff);
        n.setTypeface(Typeface.DEFAULT_BOLD);
        t.addView(n);
        t.addView(text(ip, 13, 0xff9a9aab));
        r.addView(t, new LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, 1));
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(LinearLayout.LayoutParams.MATCH_PARENT, LinearLayout.LayoutParams.WRAP_CONTENT);
        lp.bottomMargin = dp(10);
        r.setLayoutParams(lp);
        return r;
    }

    /** Card de acao (rolagem horizontal): icone redondo em cima, rotulo embaixo. */
    private View action(int icon, String label, View.OnClickListener click) {
        LinearLayout c = new LinearLayout(this);
        c.setOrientation(LinearLayout.VERTICAL);
        c.setGravity(Gravity.CENTER);
        c.setBackgroundResource(R.drawable.card);
        c.setFocusable(true);
        c.setClickable(true);
        c.setOnClickListener(click);
        c.setPadding(dp(8), dp(12), dp(8), dp(10));
        c.addView(icon(icon), new LinearLayout.LayoutParams(dp(44), dp(44)));
        TextView t = text(label, 13, 0xffe6e6ee);
        t.setGravity(Gravity.CENTER);
        t.setPadding(0, dp(8), 0, 0);
        c.addView(t);
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(dp(104), dp(112));
        lp.leftMargin = lp.rightMargin = dp(5);
        c.setLayoutParams(lp);
        return c;
    }

    private ImageView icon(int res) {
        ImageView i = new ImageView(this);
        i.setImageResource(res);
        i.setBackgroundResource(R.drawable.icon_bg);
        i.setScaleType(ImageView.ScaleType.CENTER);
        return i;
    }

    private TextView text(String s, int sp, int color) {
        TextView t = new TextView(this);
        t.setText(s);
        t.setTextSize(sp);
        t.setTextColor(color);
        return t;
    }

    private void expand() {
        form.animate().cancel();
        form.setVisibility(View.VISIBLE);
        form.setAlpha(0f);
        form.setTranslationY(-dp(12));
        form.animate().alpha(1f).translationY(0).setDuration(180).start();
        addr.requestFocus();
        addr.setSelection(addr.getText().length());
        getSystemService(InputMethodManager.class).showSoftInput(addr, 0);
    }

    private void collapse() {
        if (form.getVisibility() != View.VISIBLE) return;
        Notice.hide(addrErr);
        getSystemService(InputMethodManager.class).hideSoftInputFromWindow(addr.getWindowToken(), 0);
        form.animate().alpha(0f).translationY(-dp(12)).setDuration(150).withEndAction(() -> form.setVisibility(View.GONE)).start();
    }

    private void open(Found f) {
        stopDiscovery();
        pref.edit().putString("base", f.base).putString("name", f.name).apply();
        startActivity(new Intent(this, PanelActivity.class).putExtra("base", f.base).putExtra("sha", f.sha).putExtra("name", f.name).putExtra("hash", f.hash));
        finish();
    }

    /** Aceita "IP:porta", "https://IP:porta/..." ou um texto com o link (QR). */
    static String parse(String s) {
        Matcher m = Pattern.compile("(?:https?://)?((?:\\d{1,3}\\.){3}\\d{1,3}|\\[[0-9a-fA-F:]+\\]|[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,})(?::(\\d{1,5}))?").matcher(s.trim());
        if (!m.find()) return null;
        return "https://" + m.group(1) + ":" + (m.group(2) == null ? "8300" : m.group(2));
    }

    private void openTyped(String s) {
        String base = parse(s);
        if (base == null) {
            if (form.getVisibility() != View.VISIBLE) expand();
            Notice.show(addrErr, "Endereço inválido. Ex.: 192.168.0.10:8300");
            return;
        }
        Notice.hide(addrErr);
        Found f = new Found();
        f.name = base.replace("https://", "");
        f.base = base;
        f.sha = pinOf(s);
        f.hash = hashOf(s); // QR do projetor: #pair=... ou #signup=... segue para o painel
        open(f);
    }

    /** Impressao do certificado que veio no QR da tela do projetor (inicio do SHA-256). */
    static String pinOf(String s) {
        Matcher m = Pattern.compile("[?&]pin=([0-9a-f]{32})(?![0-9a-f])").matcher(s);
        return m.find() ? m.group(1) : null;
    }

    /** "#pair=..." ou "#signup=..." de um link lido no QR (so caracteres seguros). */
    static String hashOf(String s) {
        Matcher m = Pattern.compile("#((?:pair|signup)=[A-Za-z0-9_-]+)").matcher(s);
        return m.find() ? "#" + m.group(1) : null;
    }

    @Override protected void onActivityResult(int req, int res, Intent data) {
        if (req == REQ_QR && res == RESULT_OK && data != null && data.getStringExtra("SCAN_RESULT") != null) openTyped(data.getStringExtra("SCAN_RESULT"));
    }

    private int dp(int v) { return (int) (v * getResources().getDisplayMetrics().density); }

    /** Confirma (POWER e alternancia) e manda o POWER por infravermelho fora da UI thread. */
    static void irPower(final Activity a, final Notice n) {
        new android.app.AlertDialog.Builder(a)
            .setTitle("O projetor está desligado?")
            .setMessage("O liga/desliga do controle alterna: se o projetor estiver ligado, ele desliga. Aponte o celular para o projetor.")
            .setNegativeButton("Cancelar", null)
            .setPositiveButton("Ligar", (d, w) -> new Thread(() -> {
                String err = null;
                try { IrPower.send(a); } catch (Exception e) { err = e.getMessage(); }
                final String fe = err;
                a.runOnUiThread(() -> { if (fe == null) n.ok("Sinal enviado. O projetor leva alguns segundos para ligar."); else n.warn("Falha no infravermelho: " + fe); });
            }).start())
            .show();
    }
}
