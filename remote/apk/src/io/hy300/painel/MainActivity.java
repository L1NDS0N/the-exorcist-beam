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
 * reiniciar, status, iniciar no boot, porta, HTTPS, so-leitura, atualizar), Root (senha, regerar,
 * encerrar sessoes) e Logs (do agente).
 * Tudo vem do agente no servidor local 127.0.0.1:8301 (/access e /admin/*), que so atende o APK.
 */
public class MainActivity extends Activity {
    static final String LOCAL = "http://127.0.0.1:8301";
    static final int BG = Color.rgb(18, 18, 22), FG = Color.rgb(230, 230, 236), DIM = Color.rgb(150, 150, 160), ACCENT = Color.rgb(206, 203, 246);
    private final Handler ui = new Handler(Looper.getMainLooper());
    /** O que nao pode se perder ao trocar de aba ou sair do app (o refresh() limpa a fila do ui). */
    private final Handler keep = new Handler(Looper.getMainLooper());
    private AccessView access;
    private FrameLayout content;
    private final Button[] tabs = new Button[5];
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
        String[] names = {"Início", "Usuários", "Servidor", "Root", "Logs"};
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
        clear();
        if (t == 0) { content.addView(access); }
        refresh();
    }

    private void refresh() {
        ui.removeCallbacksAndMessages(null);
        if (tab == 0) loadAccess();
        else if (tab == 1) loadUsers();
        else if (tab == 2) loadServer();
        else if (tab == 3) loadRoot();
        else loadLogs();
    }

    // ---------- HTTP ----------

    interface Done { void run(String body, String err); }

    /** Chamada ao agente fora da thread de UI; o resultado volta na UI. */
    private void call(String method, String path, String body, Done done) { call(method, path, body, 5000, ui, done); }

    private void call(String method, String path, String body, int readMs, Handler h, Done done) {
        new Thread(() -> {
            String out = null, err = null;
            try { out = http(method, path, body, readMs); }
            catch (Refused e) { err = e.getMessage(); }
            catch (Exception e) { err = "O servidor não respondeu"; }
            final String o = out, er = err;
            h.post(() -> done.run(o, er));
        }).start();
    }

    /** O agente respondeu com erro; a mensagem e a dele. */
    static class Refused extends Exception { Refused(String m) { super(m); } }

    static String http(String method, String path, String body, int readMs) throws Exception {
        HttpURLConnection c = (HttpURLConnection) new URL(LOCAL + path).openConnection();
        c.setConnectTimeout(1500); c.setReadTimeout(readMs);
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
        if (code >= 400) throw new Refused(text.trim().isEmpty() ? "erro " + code : text.trim());
        return text;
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
        call("GET", "/admin/logins", null, (b, err) -> {
            if (tab != 1) return;
            if (err == null) logins(list, b);
            loadOnline(list);
        });
    }

    /** Pedidos de entrada que ninguem respondeu no aviso da tela. */
    private void logins(LinearLayout list, String body) {
        try {
            JSONArray a = new JSONArray(body);
            if (a.length() == 0) return;
            header(list, "Esperando aprovação");
            for (int i = 0; i < a.length(); i++) {
                JSONObject o = a.getJSONObject(i);
                String id = o.optString("id"), who = o.optString("user"), detail = o.optString("detail"), ip = o.optString("ip");
                row(list, who + (detail.isEmpty() ? "" : " (" + detail + ")") + "  ·  " + o.optString("device") + (ip.isEmpty() ? "" : "  ·  " + ip)
                                + "  ·  " + when(o.optString("time")),
                        button("Negar", v -> call("POST", "/admin/logins/" + enc(id), "{\"ok\":false}", reloadOr("Entrada de " + who + " negada"))),
                        button("Autorizar", v -> call("POST", "/admin/logins/" + enc(id), "{\"ok\":true}", reloadOr(who + " autorizado"))));
            }
        } catch (Exception e) { note(list, "Resposta inválida"); }
    }

    private void loadOnline(LinearLayout list) {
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
                    String pin = s.optString("pin");
                    if (pin.length() >= 16) note(list, "Código de segurança: " + pin.substring(0, 16).toUpperCase().replaceAll("(.{4})(?=.)", "$1 ")
                            + "  ·  confira no celular ao conectar pela primeira vez");
                    int want = s.optInt("wantPort");
                    if (want != 0 && !String.valueOf(want).equals(s.optString("port")))
                        note(list, "A porta " + want + " não abriu; o servidor voltou para a " + s.optString("port") + ".");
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
            if (up) try { serverOptions(list, new JSONObject(b)); } catch (Exception e) { note(list, "Resposta inválida"); }
        });
    }

    private void serverOptions(LinearLayout list, JSONObject s) {
        if (!s.has("approveLogins")) { note(list, "Atualize o agente para ver mais opções aqui."); return; }
        boolean https = s.optBoolean("https"), ro = s.optBoolean("readOnly"), ask = s.optBoolean("approveLogins");
        header(list, "Acesso");
        row(list, "Aprovar no projetor quem entra com senha: " + onOff(ask), button(ask ? "Desligar" : "Ligar",
                v -> saveServer("{\"approveLogins\":" + !ask + "}", false)));
        row(list, "Modo só-leitura (só o root muda o projetor pelo painel): " + onOff(ro), button(ro ? "Desligar" : "Ligar",
                v -> saveServer("{\"readOnly\":" + !ro + "}", false)));
        if (s.has("guest")) {
            boolean guest = s.optBoolean("guest");
            row(list, "Modo convidado (quem não é admin só usa o controle e a mídia): " + onOff(guest), button(guest ? "Desligar" : "Ligar",
                    v -> saveServer("{\"guest\":" + !guest + "}", false)));
        }
        header(list, "Endereço");
        row(list, "Porta do painel: " + s.optString("port"), button("Trocar", v -> askPort(s.optString("port"))));
        row(list, "HTTPS: " + onOff(https), button(https ? "Desligar" : "Ligar", v -> confirm(https ? "Desligar o HTTPS?" : "Ligar o HTTPS?",
                (https ? "Sem HTTPS, a senha passa sem proteção na rede, e o espelho ao vivo, compartilhar a tela e as notificações param de funcionar.\n" : "")
                        + "O servidor reinicia, o endereço muda e todos precisam entrar de novo. O QR novo fica em Início.",
                () -> saveServer("{\"https\":" + !https + "}", true))));
        String duck = s.optString("duckdns");
        if (!duck.isEmpty()) {
            boolean ext = !s.optBoolean("duckdnsOff");
            row(list, "Acesso externo (" + duck + ".duckdns.org): " + onOff(ext), button(ext ? "Desligar" : "Ligar",
                    v -> saveServer("{\"duckdns\":" + !ext + "}", false)));
        }
        JSONObject n = s.optJSONObject("notify");
        if (n != null) {
            header(list, "Avisos na tela");
            boolean con = n.optBoolean("connect"), upd = n.optBoolean("updates");
            String chat = n.optString("chat", "who");
            row(list, "Alguém conectou: " + onOff(con), button(con ? "Desligar" : "Ligar", v -> saveServer("{\"notify\":{\"connect\":" + !con + "}}", false)));
            String next = chat.equals("full") ? "who" : chat.equals("who") ? "off" : "full";
            row(list, "Mensagens do chat: " + chatLabel(chat), button("Trocar para: " + chatLabel(next),
                    v -> saveServer("{\"notify\":{\"chat\":\"" + next + "\"}}", false)));
            row(list, "Atualizações: " + onOff(upd), button(upd ? "Desligar" : "Ligar", v -> saveServer("{\"notify\":{\"updates\":" + !upd + "}}", false)));
        }
        header(list, "Diagnóstico");
        row(list, "Wi-Fi e teste de conexão (IP e DuckDNS)", button("Testar", v -> diagnose()));
        header(list, "Atualização");
        if (s.has("autoUpdate")) {
            boolean auto = s.optBoolean("autoUpdate");
            row(list, "Atualizar sozinho quando ninguém estiver usando: " + onOff(auto), button(auto ? "Desligar" : "Ligar",
                    v -> saveServer("{\"autoUpdate\":" + !auto + "}", false)));
        }
        JSONObject avail = s.optJSONObject("update");
        if (avail != null) note(list, "Versão " + avail.optString("tag") + " disponível (verificada automaticamente ao ligar e 1 vez por dia).");
        row(list, "Versão instalada: " + s.optString("version"), button(avail != null ? "Ver notas e instalar" : "Procurar atualização", v -> checkUpdate()));
    }

    static String chatLabel(String c) {
        return c.equals("full") ? "mostrar a mensagem" : c.equals("off") ? "não mostrar" : "só avisar quem mandou";
    }

    // ---------- Diagnostico ----------

    private void diagnose() {
        StringBuilder sb = new StringBuilder();
        try {
            android.net.wifi.WifiManager wm = (android.net.wifi.WifiManager) getApplicationContext().getSystemService(Context.WIFI_SERVICE);
            android.net.wifi.WifiInfo wi = wm.getConnectionInfo();
            String ssid = wi.getSSID();
            if (ssid == null || ssid.contains("unknown")) ssid = "(nome oculto pelo Android)";
            sb.append("Rede: ").append(ssid.replace("\"", "")).append("\nSinal: ").append(wi.getRssi()).append(" dBm (")
                    .append(signal(wi.getRssi())).append(")\nVelocidade do link: ").append(wi.getLinkSpeed()).append(" Mbps\n");
        } catch (Exception e) { sb.append("Wi-Fi: não deu para ler (").append(e.getClass().getSimpleName()).append(")\n"); }
        AlertDialog d = new AlertDialog.Builder(this).setTitle("Diagnóstico").setMessage(sb + "\nTestando a conexão…").setPositiveButton("OK", null).show();
        call("GET", "/admin/diag", null, 20000, ui, (b, err) -> {
            if (!d.isShowing()) return;
            StringBuilder r = new StringBuilder(sb);
            if (err != null) { d.setMessage(r.append("\nTeste: ").append(err)); return; }
            try {
                JSONObject o = new JSONObject(b);
                JSONObject w = o.optJSONObject("wifi");
                if (w != null) r.append("Quedas do Wi-Fi desde que o servidor ligou: ").append(w.optLong("drops")).append("\n");
                JSONArray p = o.optJSONArray("probes");
                r.append("\nTeste de conexão:\n");
                for (int i = 0; p != null && i < p.length(); i++) {
                    JSONObject x = p.getJSONObject(i);
                    r.append(x.optBoolean("ok") ? "OK  " : "FALHOU  ").append(x.optString("name"));
                    if (x.optBoolean("ok")) r.append(" (").append(x.optLong("ms")).append(" ms)");
                    else r.append(": ").append(x.optString("err"));
                    r.append("\n");
                }
            } catch (Exception e) { r.append("Resposta inválida"); }
            d.setMessage(r);
        });
    }

    static String signal(int rssi) {
        return rssi >= -55 ? "ótimo" : rssi >= -67 ? "bom" : rssi >= -75 ? "fraco" : "muito fraco";
    }

    static String onOff(boolean v) { return v ? "ligado" : "desligado"; }

    private void saveServer(String json, boolean restart) {
        call("POST", "/admin/server", json, (b, err) -> {
            if (err != null) { toast(err); return; }
            if (restart) stopServer(true); else { toast("Salvo"); refresh(); }
        });
    }

    private void askPort(String current) {
        EditText in = new EditText(this);
        in.setInputType(InputType.TYPE_CLASS_NUMBER);
        in.setHint("1 a 65535 (padrão 8300)");
        new AlertDialog.Builder(this).setTitle("Nova porta do painel").setMessage("Agora é a " + current
                        + ". O servidor reinicia e o endereço muda: o QR novo fica em Início.").setView(in)
                .setNegativeButton("Cancelar", null)
                .setPositiveButton("Salvar", (d, w) -> {
                    try { saveServer("{\"port\":" + Integer.parseInt(in.getText().toString().trim()) + "}", true); }
                    catch (NumberFormatException e) { toast("Digite só números"); }
                }).show();
    }

    // ---------- Atualizacao ----------

    private void checkUpdate() {
        toast("Consultando o GitHub…");
        call("GET", "/admin/update", null, 25000, ui, (b, err) -> {
            if (err != null) { message("Atualização", err); return; }
            try {
                JSONObject o = new JSONObject(b);
                if (!o.optBoolean("newer")) { message("Atualização", "Você já está na última versão (" + o.optString("current") + ")."); return; }
                String notes = o.optString("notes").trim();
                if (notes.length() > 1500) notes = notes.substring(0, 1500) + "…";
                confirm("Atualizar para a " + o.optString("latest") + "?", "O painel fica fora do ar por cerca de um minuto. Se a versão nova não subir, a atual volta sozinha.\n\n" + notes,
                        this::installUpdate);
            } catch (Exception e) { toast("Resposta inválida"); }
        });
    }

    private void installUpdate() {
        AlertDialog d = new AlertDialog.Builder(this).setTitle("Atualizando").setMessage("Baixando a versão nova… Deixe esta tela aberta.").setCancelable(false).show();
        call("POST", "/admin/update", "", 10 * 60 * 1000, keep, (b, err) -> {
            if (err != null) { close(d); message("Não deu para atualizar", err); return; }
            String version = "";
            try { version = new JSONObject(b).optString("version"); } catch (Exception ignored) { }
            final String want = version;
            d.setMessage("Reiniciando o servidor na " + want + "…");
            new Thread(() -> {
                String msg;
                if (want.equals(restartAndWait())) msg = "O servidor está na " + want + "." + updateApp();
                else {
                    BootReceiver.rollback();
                    String back = restartAndWait();
                    msg = "A versão nova não subiu. " + (back != null ? "O servidor voltou para a " + back + "." : "O servidor também não voltou: desligue e ligue o projetor da tomada.");
                }
                final String m = msg;
                keep.post(() -> { close(d); message("Atualização", m); if (visible) refresh(); });
            }).start();
        });
    }

    /** Depois do agente, o app: o agente baixa o APK da mesma release, confere o hash e instala se mudou.
     *  A instalacao fecha este app; o agente o reabre e mostra as notas da versao num aviso. */
    private static String updateApp() {
        try {
            JSONObject o = new JSONObject(http("POST", "/admin/update/apk", "", 10 * 60 * 1000));
            return o.optBoolean("same") ? " O app já estava atualizado." : " O app novo vai ser instalado agora: a tela fecha e abre sozinha.";
        } catch (Exception e) { return " O app não foi atualizado: " + e.getMessage(); }
    }

    /** Encerra o agente, sobe de novo e devolve a versao no ar (null = nao respondeu em ~40 s). */
    private static String restartAndWait() {
        try { http("POST", "/admin/server/stop", "", 5000); } catch (Exception ignored) { }
        try {
            Thread.sleep(1500);
            BootReceiver.startAgent();
            for (int i = 0; i < 20; i++) {
                try { return new JSONObject(http("GET", "/admin/status", null, 3000)).optString("version"); }
                catch (Exception e) { Thread.sleep(2000); }
            }
        } catch (InterruptedException ignored) { }
        return null;
    }

    private void close(AlertDialog d) { if (!isDestroyed() && d.isShowing()) d.dismiss(); }

    private void message(String title, String msg) {
        if (isFinishing() || isDestroyed()) return;
        new AlertDialog.Builder(this).setTitle(title).setMessage(msg).setPositiveButton("OK", null).show();
    }

    private void stopServer(boolean restart) {
        call("POST", "/admin/server/stop", "", (b, err) -> {
            if (err != null) { toast(err); return; }
            if (restart) { toast("Reiniciando o servidor…"); keep.postDelayed(this::startServer, 1500); }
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

    // ---------- Logs ----------

    private void loadLogs() {
        LinearLayout list = page();
        call("GET", "/admin/logs", null, (b, err) -> {
            if (tab != 4) return;
            row(list, "Mais recentes primeiro, desde que o servidor ligou", button("Atualizar", v -> refresh()));
            if (err != null) { note(list, err); return; }
            try {
                JSONArray a = new JSONArray(b);
                if (a.length() == 0) note(list, "Nada registrado ainda.");
                for (int i = 0; i < Math.min(a.length(), 100); i++) {
                    TextView t = note(list, a.getString(i));
                    t.setTypeface(Typeface.MONOSPACE);
                    t.setTextSize(12);
                    t.setFocusable(true); // D-pad consegue rolar a lista
                }
            } catch (Exception e) { note(list, "Resposta inválida"); }
        });
    }

    // ---------- UI ----------

    /** Esvazia a pagina. O foco vai antes para a aba atual: se ficasse num botao removido, o Android
     *  o mandaria para a primeira aba, e o app pularia para Início. */
    private void clear() {
        if (content.hasFocus()) tabs[tab].requestFocus();
        content.removeAllViews();
    }

    private LinearLayout page() {
        clear();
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

    private void row(LinearLayout l, String label, Button... buttons) {
        LinearLayout r = new LinearLayout(this);
        r.setGravity(Gravity.CENTER_VERTICAL);
        r.addView(text(label, 15, FG), new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1));
        for (Button b : buttons) r.addView(b);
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
