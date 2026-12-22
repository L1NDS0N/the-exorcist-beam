package io.hy300.painel;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.graphics.Canvas;
import android.graphics.Color;
import android.graphics.Paint;
import android.graphics.Typeface;
import android.graphics.drawable.GradientDrawable;
import android.graphics.drawable.StateListDrawable;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.text.InputType;
import android.view.Gravity;
import android.view.KeyEvent;
import android.view.View;
import android.view.ViewGroup;
import android.widget.Button;
import android.widget.EditText;
import android.widget.FrameLayout;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;

/**
 * App na grade do projetor: painel de administracao do servidor (issues #29 e #37), por D-pad, em abas.
 * Inicio (QR e endereco), Usuarios (online, lista, bloqueio, historico), Servidor (ligar/desligar,
 * reiniciar, status, iniciar no boot) e Root (senha, regerar, encerrar sessoes).
 * Tudo vem do agente no servidor local 127.0.0.1:8301 (/access e /admin/*), que so atende o APK.
 */
public class MainActivity extends Activity {
    static final String LOCAL = "http://127.0.0.1:8301";
    static final int BG = Color.rgb(18, 18, 22), FG = Color.rgb(230, 230, 236), DIM = Color.rgb(150, 150, 160), ACCENT = Color.rgb(206, 203, 246);
    private final Handler ui = new Handler(Looper.getMainLooper());
    private AccessView access;
    private FrameLayout content;
    private final Button[] tabs = new Button[4];
    private int tab;
    private boolean started, visible, stopped;

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        LinearLayout root = new LinearLayout(this);
        root.setOrientation(LinearLayout.VERTICAL);
        root.setBackgroundColor(BG);
        LinearLayout bar = new LinearLayout(this);
        bar.setGravity(Gravity.CENTER);
        bar.setPadding(0, dp(8), 0, dp(4));
        String[] names = {"Início", "Usuários", "Servidor", "Root"};
        for (int i = 0; i < names.length; i++) {
            final int t = i;
            tabs[i] = button(names[i], v -> select(t));
            tabs[i].setOnFocusChangeListener((v, f) -> { if (f && tab != t) select(t); });
            bar.addView(tabs[i]);
        }
        root.addView(bar);
        content = new FrameLayout(this);
        root.addView(content, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, 0, 1));
        access = new AccessView(this);
        root.setSystemUiVisibility(View.SYSTEM_UI_FLAG_FULLSCREEN | View.SYSTEM_UI_FLAG_HIDE_NAVIGATION | View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY);
        setContentView(root);
        select(0);
        tabs[0].requestFocus();
    }

    @Override protected void onResume() { super.onResume(); visible = true; refresh(); }
    @Override protected void onPause() { super.onPause(); visible = false; ui.removeCallbacksAndMessages(null); }

    @Override public boolean onKeyDown(int code, KeyEvent e) {
        if (tab == 0 && (code == KeyEvent.KEYCODE_DPAD_CENTER || code == KeyEvent.KEYCODE_ENTER) && tabs[0].hasFocus()) {
            if (stopped) { startServer(); return true; }
            loadAccess(); return true;
        }
        return super.onKeyDown(code, e);
    }

    private void select(int t) {
        tab = t;
        for (int i = 0; i < tabs.length; i++) tabs[i].setSelected(i == t);
        content.removeAllViews();
        if (t == 0) { content.addView(access); }
        refresh();
    }

    private void refresh() {
        ui.removeCallbacksAndMessages(null);
        if (tab == 0) loadAccess();
        else if (tab == 1) loadUsers();
        else if (tab == 2) loadServer();
        else loadRoot();
    }

    // ---------- HTTP ----------

    interface Done { void run(String body, String err); }

    /** Chamada ao agente fora da thread de UI; o resultado volta na UI. */
    private void call(String method, String path, String body, Done done) {
        new Thread(() -> {
            String out = null, err = null;
            try {
                HttpURLConnection c = (HttpURLConnection) new URL(LOCAL + path).openConnection();
                c.setConnectTimeout(1500); c.setReadTimeout(5000);
                c.setRequestMethod(method);
                if (body != null) {
                    c.setDoOutput(true);
                    c.setRequestProperty("Content-Type", "application/json");
                    try (OutputStream o = c.getOutputStream()) { o.write(body.getBytes("UTF-8")); }
                }
                int code = c.getResponseCode();
                InputStream in = code < 400 ? c.getInputStream() : c.getErrorStream();
                String text = "";
                if (in != null) try (InputStream i = in) { text = read(i); }
                if (code < 400) out = text; else err = text.trim().isEmpty() ? "erro " + code : text.trim();
            } catch (Exception e) { err = "O servidor não respondeu"; }
            final String o = out, er = err;
            ui.post(() -> done.run(o, er));
        }).start();
    }

    static String read(InputStream in) throws java.io.IOException {
        ByteArrayOutputStream out = new ByteArrayOutputStream();
        byte[] buf = new byte[4096]; int n;
        while ((n = in.read(buf)) > 0) out.write(buf, 0, n);
        return out.toString("UTF-8");
    }

    private Done reloadOr(String okMsg) {
        return (b, err) -> { toast(err != null ? err : okMsg); refresh(); };
    }

    // ---------- Inicio ----------

    private void loadAccess() {
        call("GET", "/access", null, (b, err) -> {
            if (tab != 0) return;
            if (err != null) {
                if (stopped) { access.set(null, "Servidor desligado", "Aperte OK para ligar"); return; }
                access.set(null, started ? "Ligando o servidor…" : "O servidor não respondeu", "Tentando de novo em alguns segundos");
                if (!started) startAgent();
                if (visible) ui.postDelayed(this::loadAccess, 3000);
                return;
            }
            try {
                JSONObject a = new JSONObject(b);
                String alt = a.optString("alt", "");
                String line = a.optString("host") + "  ·  porta " + a.optString("port");
                access.set(a.optString("qr").split(","), a.optString("link"), alt.isEmpty() ? line : line + "   ou   " + alt);
            } catch (Exception e) { access.set(null, "Resposta inválida do servidor", ""); }
        });
    }

    private void startAgent() {
        started = true;
        try { startForegroundService(new Intent(this, AgentService.class)); } catch (Exception ignored) { }
    }

    private void startServer() {
        stopped = false; started = false;
        startAgent();
        toast("Ligando o servidor…");
        ui.postDelayed(this::refresh, 4000);
    }

    // ---------- Usuarios ----------

    private void loadUsers() {
        LinearLayout list = page();
        call("GET", "/admin/online", null, (b, err) -> {
            if (tab != 1) return;
            header(list, "Online agora");
            if (err != null) { note(list, err); return; }
            try {
                JSONArray a = new JSONArray(b);
                if (a.length() == 0) note(list, "Ninguém com o painel aberto.");
                for (int i = 0; i < a.length(); i++) {
                    JSONObject o = a.getJSONObject(i);
                    String name = o.optString("name");
                    row(list, name + "  ·  " + o.optString("device"), button("Desconectar", v -> confirm("Desconectar " + name + "?",
                            "Encerra as sessões dele. Ele precisa entrar de novo.", () -> call("POST", "/admin/users/" + enc(name) + "/disconnect", "", reloadOr(name + " desconectado")))));
                }
            } catch (Exception e) { note(list, "Resposta inválida"); }
            loadUserList(list);
        });
    }

    private void loadUserList(LinearLayout list) {
        call("GET", "/admin/users", null, (b, err) -> {
            if (tab != 1) return;
            header(list, "Usuários");
            if (err != null) { note(list, err); return; }
            try {
                JSONArray a = new JSONArray(b);
                for (int i = 0; i < a.length(); i++) {
                    JSONObject o = a.getJSONObject(i);
                    String name = o.optString("name");
                    boolean blocked = o.optBoolean("blocked"), root = o.optBoolean("root");
                    String info = name + "  ·  " + ("admin".equals(o.optString("role")) ? "admin" : "usuário")
                            + (root ? " (root)" : "") + (blocked ? "  ·  BLOQUEADO" : "") + "  ·  " + o.optInt("sessions") + " sessões";
                    Button blk = button(blocked ? "Desbloquear" : "Bloquear", v -> {
                        if (blocked) call("POST", "/admin/users/" + enc(name) + "/block", "{\"blocked\":false}", reloadOr(name + " desbloqueado"));
                        else confirm("Bloquear " + name + "?", "Ele é desconectado e não consegue entrar até ser desbloqueado.",
                                () -> call("POST", "/admin/users/" + enc(name) + "/block", "{\"blocked\":true}", reloadOr(name + " bloqueado")));
                    });
                    if (root) blk.setEnabled(false);
                    row(list, info, blk);
                }
            } catch (Exception e) { note(list, "Resposta inválida"); }
            loadHistory(list);
        });
    }

    private void loadHistory(LinearLayout list) {
        call("GET", "/admin/history", null, (b, err) -> {
            if (tab != 1) return;
            header(list, "Histórico de acessos");
            if (err != null) { note(list, err); return; }
            try {
                JSONArray a = new JSONArray(b);
                if (a.length() == 0) note(list, "Nenhum acesso registrado ainda.");
                for (int i = 0; i < Math.min(a.length(), 30); i++) {
                    JSONObject o = a.getJSONObject(i);
                    TextView t = note(list, when(o.optString("time")) + "  ·  " + o.optString("user") + "  ·  " + o.optString("method") + "  ·  " + o.optString("agent"));
                    t.setFocusable(true); // D-pad consegue rolar a lista
                }
            } catch (Exception e) { note(list, "Resposta inválida"); }
        });
    }

    // ---------- Servidor ----------

    private void loadServer() {
        LinearLayout list = page();
        SharedPreferences prefs = getSharedPreferences("painel", MODE_PRIVATE);
        call("GET", "/admin/status", null, (b, err) -> {
            if (tab != 2) return;
            header(list, "Status");
            boolean up = err == null;
            if (up) {
                try {
                    JSONObject s = new JSONObject(b);
                    note(list, "No ar  ·  versão " + s.optString("version") + "  ·  ligado há " + uptime(s.optLong("uptimeSec")));
                    note(list, "Porta " + s.optString("port") + "  ·  HTTPS " + (s.optBoolean("https") ? "ligado" : "desligado"));
                    note(list, s.optInt("users") + " usuários  ·  " + s.optInt("online") + " online  ·  " + s.optInt("sessions") + " sessões abertas");
                } catch (Exception e) { note(list, "Resposta inválida"); }
            } else {
                note(list, stopped ? "Servidor desligado." : "O servidor não respondeu.");
            }
            header(list, "Controle");
            if (up) {
                row(list, "Desligar o servidor (o projetor continua ligado)", button("Desligar", v -> confirm("Desligar o servidor?",
                        "O painel no celular para de funcionar até você ligar de novo aqui.", () -> stopServer(false))));
                row(list, "Reiniciar o servidor (só o agente, nunca o aparelho)", button("Reiniciar", v -> stopServer(true)));
            } else {
                row(list, "Ligar o servidor", button("Ligar", v -> startServer()));
            }
            boolean boot = prefs.getBoolean("boot", true);
            row(list, "Iniciar no boot: " + (boot ? "ligado" : "desligado"), button(boot ? "Desligar" : "Ligar", v -> {
                prefs.edit().putBoolean("boot", !boot).apply();
                toast(boot ? "O servidor não vai mais subir ao ligar o projetor" : "O servidor sobe ao ligar o projetor");
                refresh();
            }));
        });
    }

    private void stopServer(boolean restart) {
        call("POST", "/admin/server/stop", "", (b, err) -> {
            if (err != null) { toast(err); return; }
            if (restart) { toast("Reiniciando o servidor…"); ui.postDelayed(this::startServer, 1500); }
            else { stopped = true; toast("Servidor desligado"); ui.postDelayed(this::refresh, 800); }
        });
    }

    // ---------- Root ----------

    private void loadRoot() {
        LinearLayout list = page();
        call("GET", "/admin/status", null, (b, err) -> {
            if (tab != 3) return;
            header(list, "Conta root");
            if (err != null) { note(list, err); return; }
            String root = "";
            try { root = new JSONObject(b).optString("root"); } catch (Exception ignored) { }
            if (root.isEmpty()) { note(list, "Ainda não há usuários. Crie o primeiro pelo painel no celular."); return; }
            note(list, "O root é o primeiro administrador: " + root + ". Ele não pode ser bloqueado.");
            row(list, "Trocar a senha do root", button("Trocar senha", v -> askPassword()));
            row(list, "Regerar: senha aleatória nova, mostrada aqui com QR", button("Regerar", v -> confirm("Regerar o root?",
                    "A senha atual deixa de valer e as sessões do root são encerradas.", this::regenerate)));
            row(list, "Encerrar todas as sessões (todos precisam entrar de novo)", button("Encerrar", v -> confirm("Encerrar todas as sessões?",
                    "Todo mundo é desconectado do painel, inclusive o root.",
                    () -> call("POST", "/admin/sessions/revoke-all", "", (r, e) -> { toast(e != null ? e : "Sessões encerradas"); refresh(); }))));
        });
    }

    private void askPassword() {
        EditText in = new EditText(this);
        in.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_VISIBLE_PASSWORD);
        in.setHint("nova senha (mín. 6)");
        new AlertDialog.Builder(this).setTitle("Nova senha do root").setView(in)
                .setNegativeButton("Cancelar", null)
                .setPositiveButton("Salvar", (d, w) -> {
                    try {
                        JSONObject o = new JSONObject().put("password", in.getText().toString());
                        call("POST", "/admin/root/password", o.toString(), reloadOr("Senha do root trocada"));
                    } catch (Exception ignored) { }
                }).show();
    }

    private void regenerate() {
        call("POST", "/admin/root/regenerate", "", (b, err) -> {
            if (err != null) { toast(err); return; }
            try {
                JSONObject o = new JSONObject(b);
                AccessView qr = new AccessView(this);
                qr.hint = "Anote ou escaneie agora: a senha não aparece de novo";
                qr.set(o.optString("qr").split(","), o.optString("password"), "usuário: " + o.optString("name"));
                qr.setLayoutParams(new ViewGroup.LayoutParams(dp(420), dp(340)));
                new AlertDialog.Builder(this).setTitle("Nova senha do root").setView(qr).setPositiveButton("Pronto", null).show();
            } catch (Exception e) { toast("Resposta inválida"); }
        });
    }

    // ---------- UI ----------

    private LinearLayout page() {
        content.removeAllViews();
        ScrollView sv = new ScrollView(this);
        LinearLayout l = new LinearLayout(this);
        l.setOrientation(LinearLayout.VERTICAL);
        l.setPadding(dp(32), dp(4), dp(32), dp(16));
        sv.addView(l);
        content.addView(sv);
        return l;
    }

    private void header(LinearLayout l, String s) {
        TextView t = text(s, 18, ACCENT);
        t.setTypeface(Typeface.DEFAULT_BOLD);
        t.setPadding(0, dp(12), 0, dp(4));
        l.addView(t);
    }

    private TextView note(LinearLayout l, String s) {
        TextView t = text(s, 14, DIM);
        t.setPadding(0, dp(2), 0, dp(2));
        l.addView(t);
        return t;
    }

    private void row(LinearLayout l, String label, Button b) {
        LinearLayout r = new LinearLayout(this);
        r.setGravity(Gravity.CENTER_VERTICAL);
        r.addView(text(label, 15, FG), new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1));
        r.addView(b);
        l.addView(r);
    }

    private TextView text(String s, int sp, int color) {
        TextView t = new TextView(this);
        t.setText(s); t.setTextSize(sp); t.setTextColor(color);
        return t;
    }

    private Button button(String s, View.OnClickListener on) {
        Button b = new Button(this);
        b.setText(s); b.setAllCaps(false); b.setTextColor(FG); b.setTextSize(15);
        b.setFocusable(true);
        StateListDrawable bg = new StateListDrawable();
        bg.addState(new int[]{android.R.attr.state_focused}, round(Color.rgb(98, 88, 200)));
        bg.addState(new int[]{android.R.attr.state_selected}, round(Color.rgb(52, 50, 74)));
        bg.addState(new int[]{}, round(Color.rgb(34, 34, 42)));
        b.setBackground(bg);
        b.setPadding(dp(16), dp(6), dp(16), dp(6));
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lp.setMargins(dp(6), dp(4), dp(6), dp(4));
        b.setLayoutParams(lp);
        b.setOnClickListener(on);
        return b;
    }

    private GradientDrawable round(int c) {
        GradientDrawable g = new GradientDrawable();
        g.setColor(c); g.setCornerRadius(dp(10));
        return g;
    }

    /** Confirmacao com Cancelar focado (padrao seguro no controle remoto). */
    private void confirm(String title, String msg, Runnable yes) {
        AlertDialog d = new AlertDialog.Builder(this).setTitle(title).setMessage(msg)
                .setNegativeButton("Cancelar", null).setPositiveButton("Confirmar", (x, w) -> yes.run()).create();
        d.setOnShowListener(x -> d.getButton(AlertDialog.BUTTON_NEGATIVE).requestFocus());
        d.show();
    }

    private void toast(String s) { android.widget.Toast.makeText(this, s, android.widget.Toast.LENGTH_SHORT).show(); }

    private int dp(int v) { return (int) (v * getResources().getDisplayMetrics().density); }

    static String enc(String s) {
        try { return java.net.URLEncoder.encode(s, "UTF-8").replace("+", "%20"); } catch (Exception e) { return s; }
    }

    static String uptime(long sec) {
        long d = sec / 86400, h = sec % 86400 / 3600, m = sec % 3600 / 60;
        return d > 0 ? d + "d " + h + "h" : h > 0 ? h + "h " + m + "min" : m + "min";
    }

    /** "2026-12-22T10:00:00Z" -> "22/12 10:00" (sem depender de java.time no API 21). */
    static String when(String iso) {
        if (iso.length() < 16) return iso;
        return iso.substring(8, 10) + "/" + iso.substring(5, 7) + " " + iso.substring(11, 16);
    }

    static class AccessView extends View {
        private String[] rows;
        private String title = "", sub = "";
        String hint = "Escaneie com o celular para abrir o painel  ·  OK atualiza";
        private final Paint p = new Paint(Paint.ANTI_ALIAS_FLAG);

        AccessView(Context c) { super(c); }

        void set(String[] rows, String title, String sub) { this.rows = rows; this.title = title; this.sub = sub; invalidate(); }

        @Override protected void onDraw(Canvas c) {
            int w = getWidth(), h = getHeight();
            c.drawColor(Color.rgb(18, 18, 22));
            p.setTextAlign(Paint.Align.CENTER);
            float y;
            if (rows != null && rows.length > 0) {
                int n = rows.length, quiet = 3, side = (int) (h * 0.6f);
                int cell = Math.max(1, side / (n + quiet * 2));
                side = cell * (n + quiet * 2);
                int left = (w - side) / 2, top = (int) (h * 0.07f);
                p.setColor(Color.WHITE);
                c.drawRect(left, top, left + side, top + side, p);
                p.setColor(Color.BLACK);
                for (int r = 0; r < n; r++) {
                    String row = rows[r];
                    for (int x = 0; x < row.length(); x++) {
                        if (row.charAt(x) == '1') {
                            int px = left + (x + quiet) * cell, py = top + (r + quiet) * cell;
                            c.drawRect(px, py, px + cell, py + cell, p);
                        }
                    }
                }
                y = top + side + h * 0.09f;
            } else {
                y = h * 0.45f;
            }
            p.setColor(Color.rgb(206, 203, 246));
            p.setTypeface(Typeface.create(Typeface.MONOSPACE, Typeface.BOLD));
            p.setTextSize(h * 0.065f);
            c.drawText(title, w / 2f, y, p);
            p.setTypeface(Typeface.DEFAULT);
            p.setColor(Color.rgb(170, 170, 180));
            p.setTextSize(h * 0.04f);
            c.drawText(sub, w / 2f, y + h * 0.075f, p);
            p.setTextSize(h * 0.028f);
            p.setColor(Color.rgb(110, 110, 120));
            c.drawText(hint, w / 2f, h - h * 0.04f, p);
        }
    }
}
