package io.hy300.painel;

import android.app.Activity;
import android.content.Intent;
import android.graphics.Color;
import android.net.Uri;
import android.net.http.SslCertificate;
import android.net.http.SslError;
import android.os.Build;
import android.os.Bundle;
import android.view.View;
import android.view.WindowManager;
import android.webkit.PermissionRequest;
import android.webkit.SslErrorHandler;
import android.webkit.WebChromeClient;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import java.security.MessageDigest;

/**
 * Telao dos jogos em tela cheia, num WebView proprio (antes dependia do Chrome via "am start VIEW",
 * que e pesado em 1 GB e some quando o Chrome esta desativado). Aberta pelo agente (uid shell) com
 * --es url <https://IP:8300/tv?sala=X> --es pin <sha256 do certificado>. So navega na mesma origem
 * e so aceita certificado autoassinado se bater com a impressao digital do agente.
 */
public class TelaoActivity extends Activity {
    private WebView web;
    private String origin = "";
    private String pin = "";

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        web = new WebView(this);
        web.setBackgroundColor(Color.BLACK);
        WebSettings s = web.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setMediaPlaybackRequiresUserGesture(false); // som do telao sem toque
        web.setWebViewClient(new WebViewClient() {
            @Override public boolean shouldOverrideUrlLoading(WebView v, String url) { return !sameOrigin(url); }
            @Override public void onReceivedSslError(WebView v, SslErrorHandler h, SslError e) {
                if (sameOrigin(e.getUrl()) && pin.length() > 0 && pin.equals(sha256(e.getCertificate()))) h.proceed();
                else h.cancel();
            }
        });
        web.setWebChromeClient(new WebChromeClient() {
            @Override public void onPermissionRequest(PermissionRequest r) { r.deny(); } // so mostra
        });
        web.setFocusable(true);
        web.setFocusableInTouchMode(true);
        setContentView(web);
        open(getIntent());
    }

    @Override protected void onNewIntent(Intent i) { super.onNewIntent(i); setIntent(i); open(i); }

    @Override public void onWindowFocusChanged(boolean f) {
        super.onWindowFocusChanged(f);
        if (f) immersive();
    }

    private void immersive() {
        getWindow().getDecorView().setSystemUiVisibility(View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY
            | View.SYSTEM_UI_FLAG_FULLSCREEN | View.SYSTEM_UI_FLAG_HIDE_NAVIGATION
            | View.SYSTEM_UI_FLAG_LAYOUT_STABLE | View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN | View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION);
    }

    private void open(Intent i) {
        String url = i.getStringExtra("url");
        String p = i.getStringExtra("pin");
        if (url == null || !(url.startsWith("https://") || url.startsWith("http://"))) { finish(); return; }
        Uri u = Uri.parse(url);
        origin = u.getScheme() + "://" + u.getAuthority();
        pin = p == null ? "" : p.toLowerCase().replace(":", "");
        web.loadUrl(url);
        web.requestFocus();
    }

    private boolean sameOrigin(String url) {
        if (url == null) return false;
        Uri u = Uri.parse(url);
        return origin.equals(u.getScheme() + "://" + u.getAuthority());
    }

    private static String sha256(SslCertificate c) {
        try {
            byte[] der;
            if (Build.VERSION.SDK_INT >= 29) der = c.getX509Certificate().getEncoded();
            else der = SslCertificate.saveState(c).getByteArray("x509-certificate");
            if (der == null) return "";
            StringBuilder sb = new StringBuilder();
            for (byte x : MessageDigest.getInstance("SHA-256").digest(der)) sb.append(String.format("%02x", x));
            return sb.toString();
        } catch (Exception e) { return ""; }
    }

    @Override public void onBackPressed() { finish(); }

    @Override protected void onDestroy() { web.destroy(); super.onDestroy(); }
}
