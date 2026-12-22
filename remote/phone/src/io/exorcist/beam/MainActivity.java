package io.exorcist.beam;

import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.ClipboardManager;
import android.content.Intent;
import android.content.SharedPreferences;
import android.graphics.Typeface;
import android.net.Uri;
import android.net.nsd.NsdManager;
import android.net.nsd.NsdServiceInfo;
import android.net.wifi.WifiManager;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.text.InputType;
import android.widget.Button;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;

import java.net.Inet4Address;
import java.nio.charset.StandardCharsets;
import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * Tela inicial: acha o projetor na rede (mDNS _exorcistbeam._tcp, anunciado pelo hy300d) e abre o
 * painel dentro do app. Um so achado: entra direto. Varios: lista. Nenhum: digitar o endereco ou ler o QR.
 * Tambem recebe o link antigo exorcistbeam://espelhar do navegador e repassa ao painel.
 */
public class MainActivity extends Activity {
    static final String TYPE = "_exorcistbeam._tcp.";
    private static final int REQ_QR = 7;
    private static final long WAIT_MS = 3500;

    static final class Found { String name, base, sha; }

    private final Handler ui = new Handler(Looper.getMainLooper());
    private final List<Found> found = new ArrayList<>();
    private final ArrayDeque<NsdServiceInfo> toResolve = new ArrayDeque<>();
    private boolean resolving, auto, searching;
    private NsdManager nsd;
    private NsdManager.DiscoveryListener disc;
    private WifiManager.MulticastLock lock;
    private LinearLayout list;
    private TextView status;
    private EditText addr;
    private SharedPreferences pref;

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        pref = getSharedPreferences("cfg", MODE_PRIVATE);
        if (forwardMirrorLink(getIntent())) return;
        auto = !getIntent().getBooleanExtra("pick", false);
        int pad = dp(20);
        LinearLayout col = new LinearLayout(this);
        col.setOrientation(LinearLayout.VERTICAL);
        col.setPadding(pad, pad, pad, pad);
        TextView title = new TextView(this);
        title.setText("The Exorcist Beam");
        title.setTextSize(24);
        title.setTypeface(Typeface.DEFAULT_BOLD);
        col.addView(title);
        status = new TextView(this);
        status.setTextSize(16);
        status.setPadding(0, pad / 2, 0, pad / 2);
        col.addView(status);
        list = new LinearLayout(this);
        list.setOrientation(LinearLayout.VERTICAL);
        col.addView(list);
        Button again = new Button(this);
        again.setText("Procurar de novo");
        again.setOnClickListener(v -> { auto = false; startDiscovery(); });
        col.addView(again);
        TextView l = new TextView(this);
        l.setText("\nNão achou? Digite o endereço que aparece no QR da tela do projetor, cole o link ou leia o QR:");
        col.addView(l);
        addr = new EditText(this);
        addr.setHint("192.168.0.10:8300");
        addr.setSingleLine(true);
        addr.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_URI);
        String last = pref.getString("base", "");
        addr.setText(last.replaceFirst("^https://", ""));
        col.addView(addr);
        LinearLayout row = new LinearLayout(this);
        Button open = new Button(this);
        open.setText("Abrir");
        open.setOnClickListener(v -> openTyped(addr.getText().toString()));
        Button paste = new Button(this);
        paste.setText("Colar link");
        paste.setOnClickListener(v -> {
            ClipboardManager cm = getSystemService(ClipboardManager.class);
            CharSequence t = cm.hasPrimaryClip() && cm.getPrimaryClip().getItemCount() > 0 ? cm.getPrimaryClip().getItemAt(0).coerceToText(this) : null;
            if (t == null || parse(t.toString()) == null) { status.setText("Nenhum link do projetor na área de transferência."); return; }
            openTyped(t.toString());
        });
        Button qr = new Button(this);
        qr.setText("Ler QR");
        qr.setOnClickListener(v -> {
            try { startActivityForResult(new Intent("com.google.zxing.client.android.SCAN").putExtra("SCAN_MODE", "QR_CODE_MODE"), REQ_QR); }
            catch (ActivityNotFoundException e) { status.setText("Sem leitor de QR instalado. Leia com a câmera do celular, copie o link e toque em Colar link."); }
        });
        LinearLayout.LayoutParams w = new LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, 1);
        row.addView(open, w);
        row.addView(paste, new LinearLayout.LayoutParams(w));
        row.addView(qr, new LinearLayout.LayoutParams(w));
        col.addView(row);
        ScrollView sv = new ScrollView(this);
        sv.addView(col);
        setContentView(sv);
        nsd = getSystemService(NsdManager.class);
    }

    @Override protected void onNewIntent(Intent i) { super.onNewIntent(i); forwardMirrorLink(i); }
    @Override protected void onStart() { super.onStart(); if (nsd != null) startDiscovery(); }
    @Override protected void onStop() { stopDiscovery(); super.onStop(); }

    /** Link do painel no navegador (exorcistbeam://espelhar?base=..&t=..): abre o painel ja espelhando. */
    private boolean forwardMirrorLink(Intent i) {
        Uri u = i == null ? null : i.getData();
        if (u == null || !"exorcistbeam".equals(u.getScheme())) return false;
        String b = u.getQueryParameter("base"), t = u.getQueryParameter("t");
        i.setData(null);
        if (b == null || t == null || !b.startsWith("https://") || !t.matches("[0-9a-f]{32}")) return false;
        startActivity(new Intent(this, PanelActivity.class).putExtra("base", b.replaceAll("/+$", "")).putExtra("ticket", t));
        finish();
        return true;
    }

    private void startDiscovery() {
        stopDiscovery();
        found.clear();
        toResolve.clear();
        resolving = false;
        render();
        status.setText("Procurando o projetor na rede Wi-Fi…");
        WifiManager wm = getApplicationContext().getSystemService(WifiManager.class);
        lock = wm.createMulticastLock("exorcist-descoberta");
        lock.setReferenceCounted(false);
        lock.acquire();
        disc = new NsdManager.DiscoveryListener() {
            @Override public void onStartDiscoveryFailed(String t, int e) { ui.post(() -> { status.setText("A busca na rede falhou (" + e + "). Digite o endereço."); releaseLock(); }); }
            @Override public void onStopDiscoveryFailed(String t, int e) { }
            @Override public void onDiscoveryStarted(String t) { }
            @Override public void onDiscoveryStopped(String t) { }
            @Override public void onServiceFound(NsdServiceInfo s) { ui.post(() -> { toResolve.add(s); next(); }); }
            @Override public void onServiceLost(NsdServiceInfo s) { }
        };
        searching = true;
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
        Map<String, byte[]> a = s.getAttributes();
        Found f = new Found();
        f.name = s.getServiceName();
        f.base = "https://" + h + ":" + s.getPort();
        f.sha = a.get("sha256") == null ? null : new String(a.get("sha256"), StandardCharsets.US_ASCII).trim().toLowerCase();
        for (Found o : found) if (o.base.equals(f.base)) return;
        found.add(f);
        render();
        if (auto && f.base.equals(pref.getString("base", ""))) open(f); // o ultimo usado: entra direto
    }

    private void timeout() {
        if (!searching) return;
        if (found.isEmpty()) status.setText("Nenhum projetor achado. Mesma rede Wi-Fi? Digite o endereço ou leia o QR.");
        else if (found.size() == 1 && auto) open(found.get(0));
        else status.setText("Escolha o projetor:");
    }

    private void render() {
        list.removeAllViews();
        for (final Found f : found) {
            Button b = new Button(this);
            b.setAllCaps(false);
            b.setText(f.name + "\n" + f.base.replace("https://", ""));
            b.setOnClickListener(v -> open(f));
            list.addView(b);
        }
    }

    private void open(Found f) {
        stopDiscovery();
        pref.edit().putString("base", f.base).putString("name", f.name).apply();
        startActivity(new Intent(this, PanelActivity.class).putExtra("base", f.base).putExtra("sha", f.sha).putExtra("name", f.name));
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
        if (base == null) { status.setText("Endereço inválido. Ex.: 192.168.0.10:8300"); return; }
        Found f = new Found();
        f.name = base.replace("https://", "");
        f.base = base;
        open(f);
    }

    @Override protected void onActivityResult(int req, int res, Intent data) {
        if (req == REQ_QR && res == RESULT_OK && data != null && data.getStringExtra("SCAN_RESULT") != null) openTyped(data.getStringExtra("SCAN_RESULT"));
    }

    private int dp(int v) { return (int) (v * getResources().getDisplayMetrics().density); }
}
