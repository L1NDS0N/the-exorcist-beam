package io.hy300.painel;

import android.app.Activity;
import android.graphics.Color;
import android.os.Bundle;
import android.view.WindowManager;
import android.webkit.JavascriptInterface;
import android.webkit.PermissionRequest;
import android.webkit.WebChromeClient;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;

/** Tela cheia que mostra a tela compartilhada pelo navegador (WebRTC). So abre a pagina local do agente. */
public class ShareActivity extends Activity {
    private WebView web;

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        web = new WebView(this);
        web.setBackgroundColor(Color.BLACK);
        WebSettings s = web.getSettings();
        s.setJavaScriptEnabled(true);
        s.setMediaPlaybackRequiresUserGesture(false);
        web.setWebViewClient(new WebViewClient() {
            @Override public boolean shouldOverrideUrlLoading(WebView v, String url) { return !url.startsWith("http://127.0.0.1:8301/"); }
        });
        web.setWebChromeClient(new WebChromeClient() {
            @Override public void onPermissionRequest(PermissionRequest r) { r.deny(); } // so recebe; nada de camera/microfone
        });
        web.addJavascriptInterface(new Object() {
            @JavascriptInterface public void finish() { runOnUiThread(ShareActivity.this::finish); }
        }, "Beam");
        setContentView(web);
        web.loadUrl("http://127.0.0.1:8301/share");
    }

    @Override protected void onNewIntent(android.content.Intent i) { super.onNewIntent(i); web.reload(); }

    @Override protected void onDestroy() { web.destroy(); super.onDestroy(); }
}
