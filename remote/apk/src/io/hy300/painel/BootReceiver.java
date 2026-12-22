package io.hy300.painel;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;

import java.io.DataInputStream;
import java.io.OutputStream;
import java.net.InetSocketAddress;
import java.net.Socket;
import java.nio.ByteBuffer;
import java.nio.ByteOrder;

/**
 * Sobe o agente (hy300d) quando o projetor liga. O app nao tem permissao para rodar o agente,
 * mas o adbd do aparelho liga sozinho no boot: este receiver fala o protocolo ADB com
 * 127.0.0.1 e pede "inicie o agente se nao estiver rodando". Nada sai do aparelho.
 */
public class BootReceiver extends BroadcastReceiver {
    static final String CMD = "cd /data/local/tmp && [ -x hy300d ] && { pidof hy300d >/dev/null || setsid ./hy300d > hy300d.log 2>&1 < /dev/null & }; sleep 2";
    /** Volta ao agente anterior, guardado pela atualizacao, quando o novo nao sobe (#37). */
    static final String ROLLBACK = "cd /data/local/tmp && [ -f hy300d.old ] && { kill $(pidof hy300d) 2>/dev/null; sleep 1; mv -f hy300d.old hy300d; }";
    static final int CNXN = 0x4e584e43, OPEN = 0x4e45504f, OKAY = 0x59414b4f, CLSE = 0x45534c43, AUTH = 0x48545541, WRTE = 0x45545257;

    @Override public void onReceive(Context ctx, Intent in) {
        if (!bootEnabled(ctx)) return;
        new Thread(BootReceiver::startAgent).start();
    }

    /** Iniciar no boot (aba Servidor do app, #37). Padrao: ligado. */
    static boolean bootEnabled(Context c) {
        return c.getSharedPreferences("painel", Context.MODE_PRIVATE).getBoolean("boot", true);
    }

    /** Pede ao adbd local (root) para subir o agente; tenta por ~1 min enquanto o adbd liga. */
    static void startAgent() {
        try {
            // o adbd pode demorar alguns segundos depois do boot
            // adbd como root (aparelho debuggable): o agente precisa de root para o wakelock
            for (int port : new int[]{38291, 5555}) if (open(port, "root:")) { Thread.sleep(4000); break; }
            for (int i = 0; i < 12; i++) {
                for (int port : new int[]{38291, 5555}) if (run(port)) return;
                Thread.sleep(5000);
            }
        } catch (InterruptedException ignored) { }
    }

    static byte[] msg(int cmd, int a0, int a1, byte[] data) {
        int sum = 0;
        for (byte b : data) sum += b & 0xff;
        ByteBuffer bb = ByteBuffer.allocate(24 + data.length).order(ByteOrder.LITTLE_ENDIAN);
        bb.putInt(cmd).putInt(a0).putInt(a1).putInt(data.length).putInt(sum).putInt(~cmd).put(data);
        return bb.array();
    }

    static int[] read(DataInputStream in) throws Exception {
        byte[] h = new byte[24];
        in.readFully(h);
        ByteBuffer bb = ByteBuffer.wrap(h).order(ByteOrder.LITTLE_ENDIAN);
        int[] m = {bb.getInt(), bb.getInt(), bb.getInt(), bb.getInt()};
        byte[] d = new byte[m[3]];
        in.readFully(d);
        return m;
    }

    static void rollback() {
        for (int port : new int[]{38291, 5555}) if (open(port, "shell:" + ROLLBACK)) return;
    }

    static boolean run(int port) { return open(port, "shell:" + CMD); }

    static boolean open(int port, String service) {
        try (Socket s = new Socket()) {
            s.connect(new InetSocketAddress("127.0.0.1", port), 2000);
            s.setSoTimeout(4000);
            OutputStream out = s.getOutputStream();
            DataInputStream in = new DataInputStream(s.getInputStream());
            out.write(msg(CNXN, 0x01000001, 256 * 1024, "host::\0".getBytes("UTF-8")));
            int[] m = read(in);
            if (m[0] == AUTH || m[0] != CNXN) return false; // adb com autenticacao: nao ha o que fazer
            out.write(msg(OPEN, 1, 0, (service + "\0").getBytes("UTF-8")));
            long end = System.currentTimeMillis() + 5000;
            while (System.currentTimeMillis() < end) { // espera o comando terminar (CLSE)
                try { m = read(in); } catch (java.net.SocketTimeoutException t) { break; }
                if (m[0] == WRTE) out.write(msg(OKAY, 1, m[1], new byte[0]));
                if (m[0] == CLSE) break;
            }
            return true;
        } catch (Exception e) { android.util.Log.w("hy300boot", "porta " + port + ": " + e); return false; }
    }
}
