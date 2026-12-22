package io.hy300.painel;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.content.pm.ResolveInfo;
import android.graphics.Bitmap;
import android.graphics.Canvas;
import android.graphics.drawable.Drawable;

import java.io.File;
import java.io.FileOutputStream;
import java.util.LinkedHashMap;
import java.util.Map;

/**
 * Exporta os apps abriveis (nome + icone) para o agente, sem abrir nada na tela.
 * O agente chama: am broadcast -f 0x20 -n io.hy300.painel/.AppsReceiver
 * Saida: <externalFiles>/apps/apps.json e apps/icons/<pacote>.png
 */
public class AppsReceiver extends BroadcastReceiver {
    @Override public void onReceive(final Context ctx, Intent in) {
        final PendingResult pr = goAsync();
        new Thread(() -> {
            try { dump(ctx); } catch (Exception ignored) { }
            pr.finish();
        }).start();
    }

    private static String esc(String s) {
        StringBuilder b = new StringBuilder();
        for (char c : s.toCharArray()) {
            if (c == '"' || c == '\\') b.append('\\').append(c);
            else if (c < 0x20) b.append(' ');
            else b.append(c);
        }
        return b.toString();
    }

    private static void dump(Context ctx) throws Exception {
        PackageManager pm = ctx.getPackageManager();
        Map<String, ResolveInfo> apps = new LinkedHashMap<>();
        for (String cat : new String[]{Intent.CATEGORY_LEANBACK_LAUNCHER, Intent.CATEGORY_LAUNCHER}) {
            Intent q = new Intent(Intent.ACTION_MAIN).addCategory(cat);
            for (ResolveInfo r : pm.queryIntentActivities(q, 0)) {
                String p = r.activityInfo.packageName;
                if (!apps.containsKey(p)) apps.put(p, r);
            }
        }
        // demais apps instalados (inclusive desativados e sem icone no launcher): so nome e icone,
        // para a tela de gerenciar; "h":1 = nao abrivel
        java.util.Set<String> launch = new java.util.HashSet<>(apps.keySet());
        Map<String, android.content.pm.ApplicationInfo> rest = new LinkedHashMap<>();
        for (android.content.pm.ApplicationInfo ai : pm.getInstalledApplications(PackageManager.MATCH_DISABLED_COMPONENTS))
            if (!launch.contains(ai.packageName)) rest.put(ai.packageName, ai);
        File dir = new File(ctx.getExternalFilesDir(null), "apps");
        File icons = new File(dir, "icons");
        icons.mkdirs();
        int size = 96;
        StringBuilder json = new StringBuilder("{\"generated\":" + System.currentTimeMillis() + ",\"apps\":[");
        boolean first = true;
        for (Map.Entry<String, ResolveInfo> e : apps.entrySet()) {
            String pkg = e.getKey();
            String label = String.valueOf(e.getValue().loadLabel(pm));
            File png = new File(icons, pkg + ".png");
            if (!png.exists()) {
                try {
                    Drawable d = e.getValue().activityInfo.applicationInfo.loadIcon(pm);
                    Bitmap bm = Bitmap.createBitmap(size, size, Bitmap.Config.ARGB_8888);
                    Canvas c = new Canvas(bm);
                    d.setBounds(0, 0, size, size);
                    d.draw(c);
                    FileOutputStream o = new FileOutputStream(png);
                    bm.compress(Bitmap.CompressFormat.PNG, 100, o);
                    o.close();
                } catch (Exception ignored) { }
            }
            json.append(first ? "" : ",").append("{\"package\":\"").append(esc(pkg)).append("\",\"label\":\"").append(esc(label)).append("\"}");
            first = false;
        }
        for (Map.Entry<String, android.content.pm.ApplicationInfo> e : rest.entrySet()) {
            android.content.pm.ApplicationInfo ai = e.getValue();
            String pkg = e.getKey();
            File png = new File(icons, pkg + ".png");
            if (!png.exists()) {
                try {
                    Drawable d = ai.loadIcon(pm);
                    Bitmap bm = Bitmap.createBitmap(size, size, Bitmap.Config.ARGB_8888);
                    Canvas c = new Canvas(bm);
                    d.setBounds(0, 0, size, size);
                    d.draw(c);
                    FileOutputStream o = new FileOutputStream(png);
                    bm.compress(Bitmap.CompressFormat.PNG, 100, o);
                    o.close();
                } catch (Exception ignored) { }
            }
            json.append(first ? "" : ",").append("{\"package\":\"").append(esc(pkg)).append("\",\"label\":\"").append(esc(String.valueOf(ai.loadLabel(pm)))).append("\",\"h\":1}");
            first = false;
        }
        json.append("]}");
        File tmp = new File(dir, "apps.tmp");
        FileOutputStream o = new FileOutputStream(tmp);
        o.write(json.toString().getBytes("UTF-8"));
        o.close();
        tmp.renameTo(new File(dir, "apps.json"));
    }
}
