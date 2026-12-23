package io.hy300.painel;

import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.URL;

/** Imagem ou som que alguem mandou do proprio aparelho (#113): fica so na RAM do agente, em 127.0.0.1. */
final class LocalMedia {
    private static final String BASE = MainActivity.LOCAL + "/blob/";
    private static final int MAX = 2 << 20;

    private LocalMedia() { }

    static boolean is(String u) { return u != null && u.startsWith(BASE); }

    /** Busca fora da UI thread e espera pouco: e local, leva milissegundos. */
    static byte[] bytes(final String u) throws IOException {
        final byte[][] out = {null};
        Thread t = new Thread(() -> { try { out[0] = read(u); } catch (IOException ignored) { } });
        t.start();
        try { t.join(1500); } catch (InterruptedException e) { Thread.currentThread().interrupt(); }
        byte[] b = out[0];
        if (b == null) throw new IOException("sem resposta");
        return b;
    }

    private static byte[] read(String u) throws IOException {
        HttpURLConnection c = (HttpURLConnection) new URL(u).openConnection();
        c.setConnectTimeout(1000);
        c.setReadTimeout(1400);
        try (InputStream in = c.getInputStream()) {
            ByteArrayOutputStream b = new ByteArrayOutputStream();
            byte[] buf = new byte[16384];
            for (int n; (n = in.read(buf)) > 0; ) {
                b.write(buf, 0, n);
                if (b.size() > MAX) throw new IOException("grande demais");
            }
            return b.toByteArray();
        } finally { c.disconnect(); }
    }
}
