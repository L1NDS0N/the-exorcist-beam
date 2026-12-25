package io.exorcist.beam;

import android.app.PendingIntent;
import android.content.Intent;
import android.os.Build;
import android.service.quicksettings.Tile;
import android.service.quicksettings.TileService;
import android.util.Log;

/** Atalho nas configuracoes rapidas: liga o espelho no ultimo projetor ou desliga se ja estiver ligado. */
public class MirrorTile extends TileService {
    @Override public void onStartListening() { refresh(); }

    @Override public void onClick() {
        if (MirrorService.running) {
            startService(new Intent(this, MirrorService.class).setAction(MirrorService.STOP));
            Tile t = getQsTile();
            if (t != null) { t.setState(Tile.STATE_INACTIVE); t.updateTile(); }
            return;
        }
        Intent i = new Intent(this, MirrorStartActivity.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
        if (Build.VERSION.SDK_INT < 34) { startActivityAndCollapse(i); return; }
        try { // Android 14 so aceita PendingIntent; por reflexao porque o android.jar 30 nao tem o metodo
            TileService.class.getMethod("startActivityAndCollapse", PendingIntent.class)
                    .invoke(this, PendingIntent.getActivity(this, 0, i, PendingIntent.FLAG_IMMUTABLE));
        } catch (ReflectiveOperationException e) { Log.w("MirrorTile", e); }
    }

    private void refresh() {
        Tile t = getQsTile();
        if (t == null) return;
        t.setState(MirrorService.running ? Tile.STATE_ACTIVE : Tile.STATE_INACTIVE);
        t.updateTile();
    }
}
