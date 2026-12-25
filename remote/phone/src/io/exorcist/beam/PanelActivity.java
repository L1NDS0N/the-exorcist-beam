package io.exorcist.beam;

import android.Manifest;
import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageManager;
import android.media.projection.MediaProjectionManager;
import android.net.Uri;
import android.net.http.SslError;
import android.os.Bundle;
import android.speech.RecognizerIntent;
import android.view.Menu;
import android.view.MenuItem;
import android.webkit.CookieManager;
import android.webkit.JavascriptInterface;
import android.webkit.PermissionRequest;
import android.webkit.SslErrorHandler;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import org.json.JSONObject;

import java.net.URL;
import java.security.cert.X509Certificate;
import java.util.ArrayList;
import java.util.List;

/**
 * Painel do projetor num WebView. HTTPS com certificado proprio: aceito so se o SHA-256 bater com o
 * fixado (mesmo armazenamento do espelho) ou, no primeiro uso, com o do QR do projetor; sem QR, a pessoa confere o codigo.
 * O botao "Espelhar" do painel chama window.ExorcistBeam.mirror(base, ticket) e o espelho nativo comeca.
 */
public class PanelActivity extends Activity {
    private static final int REQ_FILE = 1, REQ_CAPTURE = 2, REQ_PERM = 3, REQ_AUDIO = 4, REQ_QR = 5, REQ_VOICE = 6;
    private WebView web;
    private String base, origin, pinKey, announced;
    private ValueCallback<Uri[]> fileCb;
    private PermissionRequest pendingPerm;
    private String mBase, mTicket, linkTicket;
    private boolean failed;
    private List<SslErrorHandler> asking; // conexoes esperando a pessoa conferir o codigo
    private Notice notice;
    private Shop shop; // so na versao da Google Play

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        base = getIntent().getStringExtra("base");
        announced = getIntent().getStringExtra("sha");
        if (base == null) { finish(); return; }
        try { URL u = new URL(base); pinKey = u.getHost() + ":" + u.getPort(); origin = u.getProtocol() + "://" + u.getAuthority(); }
        catch (java.net.MalformedURLException e) { finish(); return; }
        String name = getIntent().getStringExtra("name");
        setTitle(name == null ? "The Exorcist Beam" : name);
        notice = new Notice(this);
        web = new WebView(this);
        WebSettings s = web.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setDatabaseEnabled(true);
        s.setMediaPlaybackRequiresUserGesture(false);
        s.setAllowFileAccess(false);
        s.setUserAgentString(s.getUserAgentString() + " ExorcistBeam/1");
        CookieManager.getInstance().setAcceptCookie(true);
        CookieManager.getInstance().setAcceptThirdPartyCookies(web, false);
        web.addJavascriptInterface(new Bridge(), "ExorcistBeam");
        web.addJavascriptInterface(new AppBridge(), "BeamApp"); // leitor de QR embutido (#69)
        shop = Shop.open(this, json -> { if (ours(web.getUrl())) web.evaluateJavascript("window.onBeamPlay&&window.onBeamPlay(" + json + ")", null); });
        if (shop != null) web.addJavascriptInterface(new PlayBridge(), "BeamPlay");
        web.setWebViewClient(new Client());
        web.setWebChromeClient(new Chrome());
        web.setDownloadListener((url, ua, cd, mime, len) -> external(Uri.parse(url)));
        setContentView(notice.wrap(web));
        String hash = getIntent().getStringExtra("hash"); // QR lido na tela inicial (#pair= / #signup=)
        if (hash != null && !hash.matches("#(pair|signup)=[A-Za-z0-9_-]+")) hash = null;
        if (b != null) web.restoreState(b); else web.loadUrl(base + "/" + (hash == null ? "" : hash));
        linkTicket = getIntent().getStringExtra("ticket"); // veio do link do navegador: espelha quando o painel abrir
    }

    @Override protected void onSaveInstanceState(Bundle o) { super.onSaveInstanceState(o); web.saveState(o); }
    @Override protected void onPause() { CookieManager.getInstance().flush(); super.onPause(); }
    @Override protected void onResume() { super.onResume(); if (shop != null) shop.resume(); }
    @Override protected void onDestroy() { if (shop != null) shop.close(); if (web != null) web.destroy(); super.onDestroy(); }
    @Override public void onBackPressed() {
        if (fullscreen) { applyFullscreen(false); web.evaluateJavascript("window.dispatchEvent(new Event('beam-exit-fullscreen'))", null); return; }
        if (web != null && web.canGoBack()) web.goBack(); else super.onBackPressed(); }

    @Override public boolean onCreateOptionsMenu(Menu m) {
        m.add(0, 1, 0, "Trocar de projetor");
        m.add(0, 2, 0, "Recarregar");
        m.add(0, 3, 0, "Parar espelhamento");
        return true;
    }

    @Override public boolean onOptionsItemSelected(MenuItem i) {
        switch (i.getItemId()) {
            case 1: startActivity(new Intent(this, MainActivity.class).putExtra("pick", true)); finish(); return true;
            case 2: web.reload(); return true;
            case 3: startService(new Intent(this, MirrorService.class).setAction(MirrorService.STOP)); return true;
            default: return super.onOptionsItemSelected(i);
        }
    }

    private boolean ours(String url) { return url != null && (url.equals(origin) || url.startsWith(origin + "/")); }

    /** Primeira conexao sem QR: a pessoa compara o codigo com o do app no projetor. Cancelar e o padrao. */
    private void askTrust(SslErrorHandler h, String fp) {
        if (asking != null) { asking.add(h); return; }
        asking = new ArrayList<>();
        asking.add(h);
        String code = fp.substring(0, 16).toUpperCase().replaceAll("(.{4})(?=.)", "$1 ");
        new android.app.AlertDialog.Builder(this)
            .setTitle("É o seu projetor?")
            .setMessage("Primeira conexão com " + pinKey + ".\n\nCódigo de segurança:\n" + code
                    + "\n\nConfira se é igual ao do app The Exorcist Beam no projetor, em Servidor. Se não for, cancele.")
            .setCancelable(false)
            .setNegativeButton("Cancelar", (d, w) -> {
                failed = true;
                for (SslErrorHandler x : asking) x.cancel();
                asking = null;
                startActivity(new Intent(this, MainActivity.class).putExtra("pick", true));
                finish();
            })
            .setPositiveButton("É igual, conectar", (d, w) -> {
                getSharedPreferences("pins", MODE_PRIVATE).edit().putString(pinKey, fp).apply();
                for (SslErrorHandler x : asking) x.proceed();
                asking = null;
            })
            .show();
    }

    private void external(Uri u) {
        try { startActivity(new Intent(Intent.ACTION_VIEW, u).addCategory(Intent.CATEGORY_BROWSABLE)); }
        catch (ActivityNotFoundException e) { notice.warn("Sem navegador para abrir o link"); }
    }

    private final class Client extends WebViewClient {
        @Override public boolean shouldOverrideUrlLoading(WebView v, WebResourceRequest r) {
            String u = r.getUrl().toString();
            if (ours(u)) return false;
            if ("exorcistbeam".equals(r.getUrl().getScheme())) { // painel antigo, sem a ponte
                Uri q = r.getUrl();
                if (ours(q.getQueryParameter("base")) && q.getQueryParameter("t") != null) startMirror(q.getQueryParameter("base"), q.getQueryParameter("t"));
                return true;
            }
            if (u.startsWith("intent:")) {
                try {
                    Intent it = Intent.parseUri(u, Intent.URI_INTENT_SCHEME);
                    Uri d = it.getData();
                    if (d != null && "exorcistbeam".equals(d.getScheme()) && ours(d.getQueryParameter("base")) && d.getQueryParameter("t") != null) { startMirror(d.getQueryParameter("base"), d.getQueryParameter("t")); return true; }
                } catch (java.net.URISyntaxException ignored) { }
                return true;
            }
            external(r.getUrl()); // Google, GitHub etc. vao para o navegador
            return true;
        }

        @Override public void onReceivedError(WebView v, WebResourceRequest r, android.webkit.WebResourceError e) { if (r.isForMainFrame()) failed = true; }

        @Override public void onPageFinished(WebView v, String url) {
            if (linkTicket == null || failed || asking != null || !ours(url)) return;
            String t = linkTicket;
            linkTicket = null;
            startMirror(base, t);
        }

        @Override public void onReceivedSslError(WebView v, SslErrorHandler h, SslError e) {
            X509Certificate c = e.getCertificate() == null ? null : e.getCertificate().getX509Certificate();
            if (c == null || !ours(e.getUrl())) { h.cancel(); return; }
            String fp;
            try { fp = Panel.sha256(c); } catch (java.security.cert.CertificateException x) { h.cancel(); return; }
            SharedPreferences pins = getSharedPreferences("pins", MODE_PRIVATE);
            String old = pins.getString(pinKey, null);
            if (old == null && announced == null) { askTrust(h, fp); return; }
            // announced = inicio do SHA-256 lido no QR da tela do projetor
            if (old != null ? old.equals(fp) : fp.startsWith(announced)) {
                if (old == null) pins.edit().putString(pinKey, fp).apply();
                h.proceed();
            } else {
                failed = true;
                h.cancel();
                v.loadData("<body style='background:#111;color:#eee;font-family:sans-serif;padding:24px'><h3>Certificado do projetor diferente do esperado</h3>"
                        + "<p>Por segurança o painel não foi aberto. Se você reinstalou o agente no projetor, apague os dados do app e entre de novo.</p></body>", "text/html", "utf-8");
            }
        }
    }

    private final class Chrome extends WebChromeClient {
        @Override public boolean onShowFileChooser(WebView v, ValueCallback<Uri[]> cb, FileChooserParams p) {
            if (fileCb != null) fileCb.onReceiveValue(null);
            fileCb = cb;
            try { startActivityForResult(p.createIntent(), REQ_FILE); }
            catch (ActivityNotFoundException e) { fileCb = null; return false; }
            return true;
        }

        @Override public void onPermissionRequest(PermissionRequest r) {
            if (!ours(r.getOrigin().toString().replaceAll("/+$", ""))) { r.deny(); return; }
            List<String> need = new ArrayList<>();
            for (String res : r.getResources()) {
                if (PermissionRequest.RESOURCE_VIDEO_CAPTURE.equals(res)) need.add(Manifest.permission.CAMERA);
                if (PermissionRequest.RESOURCE_AUDIO_CAPTURE.equals(res)) need.add(Manifest.permission.RECORD_AUDIO);
            }
            List<String> missing = new ArrayList<>();
            for (String p : need) if (checkSelfPermission(p) != PackageManager.PERMISSION_GRANTED) missing.add(p);
            if (missing.isEmpty()) { r.grant(r.getResources()); return; }
            if (pendingPerm != null) pendingPerm.deny();
            pendingPerm = r;
            requestPermissions(missing.toArray(new String[0]), REQ_PERM);
        }

        @Override public void onPermissionRequestCanceled(PermissionRequest r) { if (r == pendingPerm) pendingPerm = null; }
    }

    /** window.ExorcistBeam no painel: so atende quando a pagina aberta e do projetor. */
    private boolean fullscreen;

    /** Tela cheia do espelho: esconde barras (imersivo), esconde a action bar e gira para paisagem. */
    @SuppressWarnings("deprecation")
    private void applyFullscreen(boolean on) {
        fullscreen = on;
        android.view.View d = getWindow().getDecorView();
        if (on) {
            d.setSystemUiVisibility(android.view.View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY | android.view.View.SYSTEM_UI_FLAG_FULLSCREEN
                | android.view.View.SYSTEM_UI_FLAG_HIDE_NAVIGATION | android.view.View.SYSTEM_UI_FLAG_LAYOUT_STABLE
                | android.view.View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION | android.view.View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN);
            if (getActionBar() != null) getActionBar().hide();
            setRequestedOrientation(android.content.pm.ActivityInfo.SCREEN_ORIENTATION_SENSOR_LANDSCAPE);
        } else {
            d.setSystemUiVisibility(0);
            if (getActionBar() != null) getActionBar().show();
            setRequestedOrientation(android.content.pm.ActivityInfo.SCREEN_ORIENTATION_UNSPECIFIED);
        }
    }

    private final class Bridge {
        /** Tela cheia do espelho (o WebView nao tem a Fullscreen API). */
        @JavascriptInterface public void setFullscreen(final boolean on) {
            runOnUiThread(() -> { if (on && !ours(web.getUrl())) return; applyFullscreen(on); });
        }
        @JavascriptInterface public void mirror(final String b, final String t) {
            runOnUiThread(() -> { if (ours(web.getUrl()) && ours(b)) startMirror(b, t); });
        }
        /** O celular tem emissor infravermelho? (o painel so mostra "Ligar projetor" se sim) */
        @JavascriptInterface public boolean hasIr() { return IrPower.has(PanelActivity.this); }
        /** Pede confirmacao e manda o POWER por infravermelho. */
        @JavascriptInterface public void irPower() {
            runOnUiThread(() -> { if (ours(web.getUrl())) MainActivity.irPower(PanelActivity.this, notice); });
        }
        /** Folha de compartilhamento do Android com texto + PNG (QR da sala); o WebView nao tem navigator.share. */
        @JavascriptInterface public void share(final String text, final String pngBase64) {
            runOnUiThread(() -> { if (ours(web.getUrl())) shareSheet(text, pngBase64); });
        }
    }

    private void shareSheet(String text, String pngBase64) {
        Intent send = new Intent(Intent.ACTION_SEND);
        send.putExtra(Intent.EXTRA_TEXT, text == null ? "" : text);
        send.setType("text/plain");
        if (pngBase64 != null && !pngBase64.isEmpty() && pngBase64.length() < 4_000_000) {
            try {
                byte[] png = android.util.Base64.decode(pngBase64, android.util.Base64.DEFAULT);
                java.io.File d = ShareProvider.dir(this);
                d.mkdirs();
                java.io.File[] old = d.listFiles();
                if (old != null) for (java.io.File f : old) f.delete(); // so o ultimo fica no cache
                String name = "qr-" + System.currentTimeMillis() + ".png";
                try (java.io.FileOutputStream o = new java.io.FileOutputStream(new java.io.File(d, name))) { o.write(png); }
                Uri u = ShareProvider.uri(name);
                send.setType("image/png");
                send.putExtra(Intent.EXTRA_STREAM, u);
                send.setClipData(android.content.ClipData.newRawUri("", u));
                send.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
            } catch (Exception e) { /* manda so o texto */ }
        }
        try {
            startActivity(Intent.createChooser(send, "Compartilhar"));
        } catch (ActivityNotFoundException e) {
            notice.error("Nenhum app para compartilhar");
        }
    }

    /** window.BeamApp no painel: abre o leitor de QR e devolve o texto em window.onBeamQr(texto). */
    private final class AppBridge {
        @JavascriptInterface public void scanQr() {
            runOnUiThread(() -> { if (ours(web.getUrl())) startActivityForResult(new Intent(PanelActivity.this, QrActivity.class), REQ_QR); });
        }

        /** Comando de voz: janela de ditado do Android; o texto volta em window.onBeamVoice(texto), "" = cancelou, null = sem ditado. */
        @JavascriptInterface public void listen() {
            runOnUiThread(() -> {
                if (!ours(web.getUrl())) return;
                try {
                    startActivityForResult(new Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH)
                            .putExtra(RecognizerIntent.EXTRA_LANGUAGE_MODEL, RecognizerIntent.LANGUAGE_MODEL_FREE_FORM)
                            .putExtra(RecognizerIntent.EXTRA_LANGUAGE, "pt-BR")
                            .putExtra(RecognizerIntent.EXTRA_MAX_RESULTS, 1)
                            .putExtra(RecognizerIntent.EXTRA_PROMPT, "\"abrir Prime\", \"volume 30\", \"pausar\"…"), REQ_VOICE);
                } catch (ActivityNotFoundException e) { voice(null); }
            });
        }
    }

    /** window.BeamPlay no painel: licenca de apoiador pela Google Play (#16); as respostas voltam em window.onBeamPlay. */
    private final class PlayBridge {
        @JavascriptInterface public void check() { runOnUiThread(() -> { if (ours(web.getUrl())) shop.check(); }); }
        @JavascriptInterface public void buy() { runOnUiThread(() -> { if (ours(web.getUrl())) shop.buy(); }); }
        @JavascriptInterface public void done(final String data) { runOnUiThread(() -> { if (ours(web.getUrl())) shop.done(data); }); }
    }

    private void voice(String t) {
        web.evaluateJavascript("window.onBeamVoice&&window.onBeamVoice(" + (t == null ? "null" : JSONObject.quote(t)) + ")", null);
    }

    private void startMirror(String b, String t) {
        if (b == null || t == null || !t.matches("[0-9a-f]{32}") || !b.startsWith("https://")) { notice.error("Link de espelho inválido"); return; }
        mBase = b.replaceAll("/+$", "");
        mTicket = t;
        String[] ask = MirrorService.missing(this);
        if (ask.length > 0) requestPermissions(ask, REQ_AUDIO);
        else askCapture();
    }

    private void askCapture() {
        startActivityForResult(getSystemService(MediaProjectionManager.class).createScreenCaptureIntent(), REQ_CAPTURE);
    }

    @Override public void onRequestPermissionsResult(int req, String[] p, int[] r) {
        if (req == REQ_AUDIO) { askCapture(); return; } // sem a permissao, espelha so o video
        if (req == REQ_PERM && pendingPerm != null) {
            PermissionRequest pr = pendingPerm;
            pendingPerm = null;
            List<String> ok = new ArrayList<>();
            for (String res : pr.getResources()) {
                String perm = PermissionRequest.RESOURCE_VIDEO_CAPTURE.equals(res) ? Manifest.permission.CAMERA
                        : PermissionRequest.RESOURCE_AUDIO_CAPTURE.equals(res) ? Manifest.permission.RECORD_AUDIO : null;
                if (perm != null && checkSelfPermission(perm) == PackageManager.PERMISSION_GRANTED) ok.add(res);
            }
            if (ok.isEmpty()) { pr.deny(); notice.warn("Sem permissão. Libere câmera/microfone nas configurações do app."); }
            else pr.grant(ok.toArray(new String[0]));
        }
    }

    @Override protected void onActivityResult(int req, int res, Intent data) {
        if (req == REQ_QR) {
            String t = res == RESULT_OK && data != null ? data.getStringExtra("SCAN_RESULT") : null;
            if (t != null) web.evaluateJavascript("window.onBeamQr&&window.onBeamQr(" + JSONObject.quote(t) + ")", null);
        } else if (req == REQ_VOICE) {
            List<String> r = res == RESULT_OK && data != null ? data.getStringArrayListExtra(RecognizerIntent.EXTRA_RESULTS) : null;
            voice(r == null || r.isEmpty() ? "" : r.get(0));
        } else if (req == REQ_FILE) {
            if (fileCb != null) fileCb.onReceiveValue(WebChromeClient.FileChooserParams.parseResult(res, data));
            fileCb = null;
        } else if (req == REQ_CAPTURE) {
            String t = mTicket;
            mTicket = null;
            if (res != RESULT_OK || data == null || t == null) { notice.warn("Captura cancelada"); return; }
            startForegroundService(new Intent(this, MirrorService.class).setAction(MirrorService.START)
                    .putExtra("code", res).putExtra("data", data).putExtra("base", mBase).putExtra("ticket", t));
            notice.ok("Espelhando no projetor");
            moveTaskToBack(true);
        }
    }
}
