package io.exorcist.beam;

import android.Manifest;
import android.app.Activity;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.pm.PackageManager;
import android.graphics.Typeface;
import android.media.projection.MediaProjectionManager;
import android.net.Uri;
import android.os.Bundle;
import android.text.InputType;
import android.view.Gravity;
import android.widget.Button;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;

/**
 * Tela do emissor. Caminho normal: no painel (navegador do celular) o botao "Espelhar" abre
 * exorcistbeam://espelhar?base=...&t=TICKET; aqui pedimos a permissao de captura e o servico faz o resto.
 * Sem link: digita o IP:porta do projetor (aparece no QR da tela do projetor) e abre o painel para pegar um.
 */
public class MainActivity extends Activity {
    private static final int REQ_CAPTURE = 1, REQ_AUDIO = 2;
    private TextView status;
    private EditText addr;
    private String base, ticket;

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        int pad = (int) (20 * getResources().getDisplayMetrics().density);
        LinearLayout col = new LinearLayout(this);
        col.setOrientation(LinearLayout.VERTICAL);
        col.setPadding(pad, pad, pad, pad);
        TextView title = new TextView(this);
        title.setText("The Exorcist Beam — Espelho");
        title.setTextSize(22);
        title.setTypeface(Typeface.DEFAULT_BOLD);
        col.addView(title);
        status = new TextView(this);
        status.setTextSize(16);
        status.setPadding(0, pad / 2, 0, pad / 2);
        col.addView(status);
        Button stop = new Button(this);
        stop.setText("Parar espelhamento");
        stop.setOnClickListener(v -> { startService(new Intent(this, MirrorService.class).setAction(MirrorService.STOP)); refresh(); });
        col.addView(stop);
        TextView l = new TextView(this);
        l.setText("\nEndereço do projetor (o mesmo do QR na tela do projetor):");
        col.addView(l);
        addr = new EditText(this);
        addr.setHint("192.168.0.10:8300");
        addr.setSingleLine(true);
        addr.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_URI);
        final SharedPreferences pref = getSharedPreferences("cfg", MODE_PRIVATE);
        addr.setText(pref.getString("addr", ""));
        col.addView(addr);
        Button open = new Button(this);
        open.setText("Abrir o painel e tocar em Espelhar");
        open.setOnClickListener(v -> {
            String a = addr.getText().toString().trim().replaceFirst("^https?://", "").replaceAll("/+$", "");
            if (a.isEmpty()) { status.setText("Digite o IP:porta do projetor."); return; }
            if (!a.contains(":")) a += ":8300";
            pref.edit().putString("addr", a).apply();
            startActivity(new Intent(Intent.ACTION_VIEW, Uri.parse("https://" + a + "/")));
        });
        col.addView(open);
        TextView notes = new TextView(this);
        notes.setText("\nComo funciona: no painel do projetor, abra Mídia e toque em \"Espelhar a tela do celular\". "
                + "O vídeo e o som vão direto para o projetor pela rede Wi-Fi local.\n\n"
                + "• Se a tela do celular bloquear, a imagem fica preta (regra do Android), mas o som continua.\n"
                + "• Apps protegidos (Netflix, Prime Video, bancos) aparecem pretos.\n"
                + "• Alguns apps não deixam capturar o som deles.\n"
                + "• Para parar: botão acima, na notificação, ou Voltar no controle do projetor.");
        notes.setGravity(Gravity.START);
        col.addView(notes);
        ScrollView sv = new ScrollView(this);
        sv.addView(col);
        setContentView(sv);
        handle(getIntent());
    }

    @Override protected void onNewIntent(Intent i) { super.onNewIntent(i); setIntent(i); handle(i); }
    @Override protected void onResume() { super.onResume(); refresh(); }

    private void refresh() {
        if (ticket != null) return;
        status.setText(MirrorService.running ? "Espelhando no projetor." : "Parado. Toque em Espelhar no painel do projetor.");
    }

    private void handle(Intent i) {
        Uri u = i == null ? null : i.getData();
        if (u == null || !"exorcistbeam".equals(u.getScheme())) return;
        String b = u.getQueryParameter("base"), t = u.getQueryParameter("t");
        if (b == null || t == null || !b.startsWith("https://") || !t.matches("[0-9a-f]{32}")) { status.setText("Link inválido. Toque em Espelhar de novo no painel."); return; }
        base = b.replaceAll("/+$", "");
        ticket = t;
        Uri bu = Uri.parse(base);
        getSharedPreferences("cfg", MODE_PRIVATE).edit().putString("addr", bu.getHost() + ":" + (bu.getPort() > 0 ? bu.getPort() : 443)).apply();
        addr.setText(bu.getHost() + ":" + (bu.getPort() > 0 ? bu.getPort() : 443));
        i.setData(null);
        if (checkSelfPermission(Manifest.permission.RECORD_AUDIO) != PackageManager.PERMISSION_GRANTED) {
            status.setText("Permita capturar o som dos apps (o microfone não é usado).");
            requestPermissions(new String[]{Manifest.permission.RECORD_AUDIO}, REQ_AUDIO);
        } else askCapture();
    }

    @Override public void onRequestPermissionsResult(int req, String[] p, int[] r) {
        if (req == REQ_AUDIO) askCapture(); // sem a permissao, espelha so o video
    }

    private void askCapture() {
        status.setText("Confirme a captura da tela…");
        MediaProjectionManager m = getSystemService(MediaProjectionManager.class);
        startActivityForResult(m.createScreenCaptureIntent(), REQ_CAPTURE);
    }

    @Override protected void onActivityResult(int req, int res, Intent data) {
        if (req != REQ_CAPTURE) return;
        String t = ticket;
        ticket = null;
        if (res != RESULT_OK || data == null || t == null) { status.setText("Captura cancelada."); return; }
        Intent s = new Intent(this, MirrorService.class).setAction(MirrorService.START)
                .putExtra("code", res).putExtra("data", data).putExtra("base", base).putExtra("ticket", t);
        startForegroundService(s);
        status.setText("Conectando ao projetor…");
        moveTaskToBack(true); // volta para o que o usuario quer mostrar
    }
}
