package io.exorcist.beam;

import android.Manifest;
import android.app.Activity;
import android.content.ComponentName;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.media.projection.MediaProjectionManager;
import android.os.Bundle;
import android.service.quicksettings.TileService;
import android.webkit.CookieManager;
import android.widget.Toast;

/**
 * Activity transparente do atalho: pede o ticket ao ultimo projetor com a sessao do app e abre a
 * captura de tela (createScreenCaptureIntent exige Activity). Sem projetor ou sem login: abre o app.
 */
public class MirrorStartActivity extends Activity {
    private static final int REQ_CAPTURE = 1, REQ_AUDIO = 2;
    private String base, ticket;

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        base = getSharedPreferences("cfg", MODE_PRIVATE).getString("base", "");
        if (base.isEmpty()) { openApp(null); return; }
        final String cookie = CookieManager.getInstance().getCookie(base);
        new Thread(() -> {
            String t = null, err = null;
            try { t = Panel.ticket(this, base, cookie); } catch (Exception e) { err = e.getMessage(); }
            final String ft = t, fe = err;
            runOnUiThread(() -> {
                if (isFinishing()) return;
                if (ft == null) { openApp(fe == null ? "Entre no painel para espelhar." : "Projetor indisponível: " + fe); return; }
                ticket = ft;
                if (checkSelfPermission(Manifest.permission.RECORD_AUDIO) != PackageManager.PERMISSION_GRANTED)
                    requestPermissions(new String[]{Manifest.permission.RECORD_AUDIO}, REQ_AUDIO);
                else capture();
            });
        }).start();
    }

    private void capture() {
        startActivityForResult(getSystemService(MediaProjectionManager.class).createScreenCaptureIntent(), REQ_CAPTURE);
    }

    @Override public void onRequestPermissionsResult(int req, String[] p, int[] r) { if (req == REQ_AUDIO) capture(); }

    private void openApp(String msg) {
        if (msg != null) Toast.makeText(this, msg, Toast.LENGTH_LONG).show();
        startActivity(new Intent(this, MainActivity.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK));
        finish();
    }

    @Override protected void onActivityResult(int req, int res, Intent data) {
        if (req == REQ_CAPTURE && res == RESULT_OK && data != null && ticket != null) {
            startForegroundService(new Intent(this, MirrorService.class).setAction(MirrorService.START)
                    .putExtra("code", res).putExtra("data", data).putExtra("base", base).putExtra("ticket", ticket));
            TileService.requestListeningState(this, new ComponentName(this, MirrorTile.class));
        }
        finish();
    }
}
