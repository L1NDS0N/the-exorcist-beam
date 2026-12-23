package io.exorcist.beam;

import android.content.Context;
import android.content.SharedPreferences;

import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.security.KeyStore;
import java.security.MessageDigest;
import java.security.cert.CertificateException;
import java.security.cert.X509Certificate;

import javax.net.ssl.HttpsURLConnection;
import javax.net.ssl.SSLContext;
import javax.net.ssl.TrustManager;
import javax.net.ssl.TrustManagerFactory;
import javax.net.ssl.X509TrustManager;

/**
 * Conversa com o agente do projetor. O painel usa HTTPS com certificado proprio na rede local, entao:
 * certificado valido (ex.: DuckDNS) passa direto; senao so vale o que a pessoa confirmou no painel
 * (PanelActivity: QR do projetor ou codigo conferido) e qualquer troca posterior e recusada.
 */
final class Panel {
    static final class Session { String host; int port; String key; String user; boolean enc; }

    private Panel() { }

    /** Troca o ticket do painel pela chave da sessao de video. */
    static Session claim(Context ctx, String base, String ticket) throws IOException {
        URL u = new URL(base + "/api/auth/phone/claim");
        HttpURLConnection c = (HttpURLConnection) u.openConnection();
        if (c instanceof HttpsURLConnection) pin(ctx, (HttpsURLConnection) c, u.getHost() + ":" + u.getPort());
        c.setConnectTimeout(8000);
        c.setReadTimeout(15000);
        c.setRequestMethod("POST");
        c.setDoOutput(true);
        c.setRequestProperty("Content-Type", "application/json");
        try {
            JSONObject body = new JSONObject().put("ticket", ticket);
            try (OutputStream o = c.getOutputStream()) { o.write(body.toString().getBytes(StandardCharsets.UTF_8)); }
            int code = c.getResponseCode();
            String txt = read(code >= 400 ? c.getErrorStream() : c.getInputStream());
            if (code != 200) throw new IOException(txt.isEmpty() ? "erro " + code : txt.trim());
            JSONObject j = new JSONObject(txt);
            Session s = new Session();
            s.host = u.getHost();
            s.port = j.getInt("port");
            s.key = j.getString("key");
            s.user = j.optString("user");
            s.enc = j.optBoolean("enc"); // projetor antigo nao manda: espelho sem cifra
            return s;
        } catch (org.json.JSONException e) {
            throw new IOException("resposta inválida do projetor");
        } finally {
            c.disconnect();
        }
    }

    /** Pede um ticket de espelho com a sessao do painel (cookie do WebView). null = sem login. */
    static String ticket(Context ctx, String base, String cookie) throws IOException {
        URL u = new URL(base + "/api/phone/ticket");
        HttpURLConnection c = (HttpURLConnection) u.openConnection();
        if (c instanceof HttpsURLConnection) pin(ctx, (HttpsURLConnection) c, u.getHost() + ":" + u.getPort());
        c.setConnectTimeout(8000);
        c.setReadTimeout(15000);
        c.setRequestMethod("POST");
        if (cookie != null) c.setRequestProperty("Cookie", cookie);
        try {
            int code = c.getResponseCode();
            String txt = read(code >= 400 ? c.getErrorStream() : c.getInputStream());
            if (code == 401) return null;
            if (code != 200) throw new IOException(txt.isEmpty() ? "erro " + code : txt.trim());
            return new JSONObject(txt).getString("ticket");
        } catch (org.json.JSONException e) {
            throw new IOException("resposta inválida do projetor");
        } finally {
            c.disconnect();
        }
    }

    private static String read(InputStream in) throws IOException {
        if (in == null) return "";
        ByteArrayOutputStream b = new ByteArrayOutputStream();
        byte[] buf = new byte[4096];
        for (int n; (n = in.read(buf)) > 0; ) b.write(buf, 0, n);
        in.close();
        return b.toString("UTF-8");
    }

    private static void pin(Context ctx, HttpsURLConnection c, final String where) throws IOException {
        try {
            TrustManagerFactory tmf = TrustManagerFactory.getInstance(TrustManagerFactory.getDefaultAlgorithm());
            tmf.init((KeyStore) null);
            final X509TrustManager sys = (X509TrustManager) tmf.getTrustManagers()[0];
            final SharedPreferences pref = ctx.getSharedPreferences("pins", Context.MODE_PRIVATE);
            final boolean[] viaPin = {false};
            X509TrustManager tm = new X509TrustManager() {
                @Override public void checkClientTrusted(X509Certificate[] ch, String a) throws CertificateException { throw new CertificateException(); }
                @Override public X509Certificate[] getAcceptedIssuers() { return new X509Certificate[0]; }
                @Override public void checkServerTrusted(X509Certificate[] ch, String a) throws CertificateException {
                    try { sys.checkServerTrusted(ch, a); return; } catch (CertificateException ignored) { }
                    String fp = sha256(ch[0]);
                    String old = pref.getString(where, null);
                    if (old == null) throw new CertificateException("abra o painel no app e confirme o código do projetor primeiro");
                    if (!old.equals(fp)) throw new CertificateException("o certificado do projetor mudou; apague os dados do app se foi você que reinstalou o agente");
                    viaPin[0] = true;
                }
            };
            SSLContext ssl = SSLContext.getInstance("TLS");
            ssl.init(null, new TrustManager[]{tm}, null);
            c.setSSLSocketFactory(ssl.getSocketFactory());
            final javax.net.ssl.HostnameVerifier def = HttpsURLConnection.getDefaultHostnameVerifier();
            // certificado fixado vale pelo endereco; o do sistema segue a verificacao normal de nome
            c.setHostnameVerifier((h, s) -> viaPin[0] || def.verify(h, s));
        } catch (java.security.GeneralSecurityException e) {
            throw new IOException(e);
        }
    }

    static String sha256(X509Certificate c) throws CertificateException {
        try {
            byte[] d = MessageDigest.getInstance("SHA-256").digest(c.getEncoded());
            StringBuilder sb = new StringBuilder();
            for (byte x : d) sb.append(String.format("%02x", x));
            return sb.toString();
        } catch (java.security.NoSuchAlgorithmException e) { throw new CertificateException(e); }
    }
}
