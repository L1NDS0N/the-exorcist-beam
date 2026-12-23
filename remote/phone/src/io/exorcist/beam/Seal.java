package io.exorcist.beam;

import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.IOException;
import java.nio.ByteBuffer;
import java.nio.charset.StandardCharsets;
import java.security.GeneralSecurityException;
import java.security.MessageDigest;
import java.util.Arrays;

import javax.crypto.Cipher;
import javax.crypto.Mac;
import javax.crypto.spec.GCMParameterSpec;
import javax.crypto.spec.SecretKeySpec;

/**
 * Canal cifrado do espelho (BEAM2). A chave de sessao chega aos dois lados por HTTPS/agente e nunca
 * passa na rede em claro. Celular: "BEAM2 <nonceC> <prova>\n"; projetor: "OK <nonceS> <prova>\n".
 * Depois, registros [tamanho u32][AES-128-GCM de (tipo u8, flags u8, pts i64, dados)], nonce = contador.
 * Copia identica em remote/apk e remote/phone (muda so o package).
 */
final class Seal {
    static final int MAX = 4 * 1024 * 1024;
    private final SecretKeySpec key;
    private final Cipher c;
    private long n;

    Seal(String session, String nonceC, String nonceS) throws GeneralSecurityException {
        key = new SecretKeySpec(Arrays.copyOf(mac(session, "beam2 key " + nonceC + " " + nonceS), 16), "AES");
        c = Cipher.getInstance("AES/GCM/NoPadding");
    }

    static String proof(String session, String side, String nonces) throws GeneralSecurityException {
        return hex(mac(session, "beam2 " + side + " " + nonces));
    }

    static boolean same(String a, String b) {
        return MessageDigest.isEqual(a.getBytes(StandardCharsets.US_ASCII), b.getBytes(StandardCharsets.US_ASCII));
    }

    static String nonce() {
        byte[] b = new byte[16];
        new java.security.SecureRandom().nextBytes(b);
        return hex(b);
    }

    private static byte[] mac(String session, String text) throws GeneralSecurityException {
        Mac m = Mac.getInstance("HmacSHA256");
        m.init(new SecretKeySpec(session.getBytes(StandardCharsets.US_ASCII), "HmacSHA256"));
        return m.doFinal(text.getBytes(StandardCharsets.US_ASCII));
    }

    private static String hex(byte[] b) {
        StringBuilder s = new StringBuilder();
        for (byte x : b) s.append(Character.forDigit(x >> 4 & 15, 16)).append(Character.forDigit(x & 15, 16));
        return s.toString();
    }

    private void init(int mode) throws GeneralSecurityException {
        c.init(mode, key, new GCMParameterSpec(128, ByteBuffer.allocate(12).putInt(0).putLong(n++).array()));
    }

    void write(DataOutputStream o, int type, int flags, long pts, byte[] data) throws IOException {
        try {
            byte[] p = ByteBuffer.allocate(10 + data.length).put((byte) type).put((byte) flags).putLong(pts).put(data).array();
            init(Cipher.ENCRYPT_MODE);
            byte[] e = c.doFinal(p);
            o.writeInt(e.length);
            o.write(e);
            o.flush();
        } catch (GeneralSecurityException e) { throw new IOException(e); }
    }

    /** Um registro aberto: [tipo u8][flags u8][pts i64][dados]. Adulterado ou fora de ordem = IOException. */
    ByteBuffer read(DataInputStream in) throws IOException {
        int len = in.readInt();
        if (len < 26 || len > MAX + 26) throw new IOException("registro invalido");
        byte[] e = new byte[len];
        in.readFully(e);
        try {
            init(Cipher.DECRYPT_MODE);
            return ByteBuffer.wrap(c.doFinal(e));
        } catch (GeneralSecurityException x) { throw new IOException(x); }
    }
}
