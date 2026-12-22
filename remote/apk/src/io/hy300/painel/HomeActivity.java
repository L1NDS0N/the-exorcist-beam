package io.hy300.painel;

import android.app.Activity;
import android.content.ComponentName;
import android.content.Intent;
import android.content.pm.ResolveInfo;
import android.os.Bundle;

import java.util.List;

/**
 * Home invisivel. Neste firmware o fabricante bloqueia o BOOT_COMPLETED e apaga servicos de
 * acessibilidade de terceiros, mas o Android sempre abre a Home ao ligar. Ela so garante que o
 * agente esteja rodando e passa na hora para o launcher de verdade (Projectivy ou o que houver).
 */
public class HomeActivity extends Activity {
    static final String PREFERRED = "com.spocky.projengmenu";

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        if (BootReceiver.bootEnabled(this)) try { startForegroundService(new Intent(this, AgentService.class)); } catch (Exception ignored) { }
        forward();
        finish();
        overridePendingTransition(0, 0);
    }

    @Override protected void onNewIntent(Intent i) { super.onNewIntent(i); forward(); finish(); overridePendingTransition(0, 0); }

    private void forward() {
        Intent home = new Intent(Intent.ACTION_MAIN).addCategory(Intent.CATEGORY_HOME);
        List<ResolveInfo> all = getPackageManager().queryIntentActivities(home, 0);
        ResolveInfo pick = null;
        for (ResolveInfo r : all) {
            String p = r.activityInfo.packageName;
            if (p.equals(getPackageName()) || p.equals("com.android.settings") || p.equals("com.android.tv.settings")) continue;
            if (pick == null || p.equals(PREFERRED)) pick = r;
        }
        if (pick == null) return;
        Intent go = new Intent(Intent.ACTION_MAIN).addCategory(Intent.CATEGORY_HOME)
                .setComponent(new ComponentName(pick.activityInfo.packageName, pick.activityInfo.name))
                .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_NO_ANIMATION);
        startActivity(go);
    }
}
