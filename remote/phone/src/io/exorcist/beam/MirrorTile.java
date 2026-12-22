package io.exorcist.beam;

import android.content.Intent;
import android.service.quicksettings.Tile;
import android.service.quicksettings.TileService;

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
        startActivityAndCollapse(i);
    }

    private void refresh() {
        Tile t = getQsTile();
        if (t == null) return;
        t.setState(MirrorService.running ? Tile.STATE_ACTIVE : Tile.STATE_INACTIVE);
        t.updateTile();
    }
}
