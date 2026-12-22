package io.exorcist.beam;

import android.Manifest;
import android.app.Activity;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.os.Bundle;
import android.webkit.JavascriptInterface;
import android.webkit.PermissionRequest;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebResourceResponse;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;

import java.io.IOException;

/**
 * Leitor de QR embutido (#69), sem libs nem Play Services: uma pagina local (assets/qr.html) num
 * WebView usa getUserMedia + BarcodeDetector, ou jsQR (Apache-2.0, assets/jsqr.min.js) se faltar.
 * A pagina e servida em https://appassets.androidplatform.net (contexto seguro para a camera).
 * Devolve o texto em "SCAN_RESULT", como o leitor externo antigo.
 */
public class QrActivity extends Activity {
    static final String HOST = "appassets.androidplatform.net";
    private static final int REQ_CAM = 1;
    private WebView web;
    private PermissionRequest pending;
    private Notice notice;

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        setTitle("Ler QR do projetor");
        notice = new Notice(this);
        web = new WebView(this);
        WebSettings s = web.getSettings();
        s.setJavaScriptEnabled(true);
        s.setMediaPlaybackRequiresUserGesture(false);
        s.setAllowFileAccess(false);
        s.setAllowContentAccess(false);
        web.addJavascriptInterface(new Bridge(), "QrBridge");
        web.setWebViewClient(new WebViewClient() {
            @Override public WebResourceResponse shouldInterceptRequest(WebView v, WebResourceRequest r) {
                if (!HOST.equals(r.getUrl().getHost())) return new WebResourceResponse("text/plain", "utf-8", 404, "Not Found", null, null);
                String path = r.getUrl().getPath();
                String name = "/qr.html".equals(path) ? "qr.html" : "/jsqr.min.js".equals(path) ? "jsqr.min.js" : null;
                if (name == null) return new WebResourceResponse("text/plain", "utf-8", 404, "Not Found", null, null);
                try {
                    return new WebResourceResponse(name.endsWith(".js") ? "application/javascript" : "text/html", "utf-8", getAssets().open(name));
                } catch (IOException e) { return null; }
            }
            @Override public boolean shouldOverrideUrlLoading(WebView v, WebResourceRequest r) { return true; }
        });
        web.setWebChromeClient(new WebChromeClient() {
            @Override public void onPermissionRequest(PermissionRequest r) {
                if (!HOST.equals(r.getOrigin().getHost())) { r.deny(); return; }
                if (checkSelfPermission(Manifest.permission.CAMERA) == PackageManager.PERMISSION_GRANTED) {
                    r.grant(new String[]{PermissionRequest.RESOURCE_VIDEO_CAPTURE});
                    return;
                }
                pending = r;
                requestPermissions(new String[]{Manifest.permission.CAMERA}, REQ_CAM);
            }
        });
        setContentView(notice.wrap(web));
        web.loadUrl("https://" + HOST + "/qr.html");
    }

    @Override public void onRequestPermissionsResult(int req, String[] p, int[] r) {
        if (req != REQ_CAM || pending == null) return;
        PermissionRequest pr = pending;
        pending = null;
        if (r.length > 0 && r[0] == PackageManager.PERMISSION_GRANTED) pr.grant(new String[]{PermissionRequest.RESOURCE_VIDEO_CAPTURE});
        else { pr.deny(); notice.warn("Sem permissão da câmera. Libere nas configurações do app."); }
    }

    @Override protected void onDestroy() { if (web != null) web.destroy(); super.onDestroy(); }

    private final class Bridge {
        @JavascriptInterface public void result(final String text) {
            runOnUiThread(() -> {
                if (isFinishing()) return;
                setResult(RESULT_OK, new Intent().putExtra("SCAN_RESULT", text));
                finish();
            });
        }
        @JavascriptInterface public void error(final String msg) { runOnUiThread(() -> notice.warn(msg)); }
    }
}
