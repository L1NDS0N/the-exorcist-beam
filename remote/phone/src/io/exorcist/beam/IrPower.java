package io.exorcist.beam;

import android.content.Context;
import android.hardware.ConsumerIrManager;

/**
 * "Ligar projetor" pelo emissor infravermelho do celular (ConsumerIrManager).
 * Manda o POWER (NEC) de cada controle que o receptor do HY300 aceita (device tree,
 * pwm@ff200000/ir_key*: rockchip,usercode + key_table, KEY_POWER = 0x74).
 * Atencao: POWER e alternancia; quem chama deve garantir que o projetor esta desligado.
 */
final class IrPower {
    static final int FREQ = 38000;

    /**
     * Ordem dos bits. O driver rockchip_pwm_remotectl monta usercode e scancode deslocando
     * para a esquerda a cada bit recebido (scandata <<= 1), ou seja: o 1o bit no ar vira o MSB.
     * true  = manda os 16 bits do usercode e os 8 do scancode MSB-first, exatamente como o driver compara.
     * false = NEC "de livro": endereco baixo, endereco alto, comando, ~comando, cada byte LSB-first.
     * Se o teste real falhar, troque aqui.
     */
    static final boolean MSB_FIRST_AS_RECEIVED = true;

    /** {usercode, scancode do POWER}. 0x4040 tambem existe no DT, mas o POWER dele e desconhecido: fica de fora. */
    static final int[][] CODES = {
        {0xFF00, 0x57}, {0x1DCC, 0xFF}, {0xFE01, 0xBF}, {0x1608, 0x78}, {0xF708, 0x7F},
    };

    private IrPower() {}

    static boolean has(Context c) {
        ConsumerIrManager ir = (ConsumerIrManager) c.getSystemService(Context.CONSUMER_IR_SERVICE);
        return ir != null && ir.hasIrEmitter();
    }

    /** Os 32 bits na ordem de transmissao (indice 0 = primeiro no ar). */
    static boolean[] bits(int usercode, int scancode) {
        boolean[] b = new boolean[32];
        int cmd = scancode & 0xFF, inv = ~scancode & 0xFF;
        if (MSB_FIRST_AS_RECEIVED) {
            long v = ((long) (usercode & 0xFFFF) << 16) | (cmd << 8) | inv;
            for (int i = 0; i < 32; i++) b[i] = ((v >> (31 - i)) & 1) != 0;
        } else {
            int[] bytes = {usercode & 0xFF, (usercode >> 8) & 0xFF, cmd, inv};
            for (int i = 0; i < 32; i++) b[i] = ((bytes[i / 8] >> (i % 8)) & 1) != 0;
        }
        return b;
    }

    /** Padrao NEC em microssegundos (marca, espaco, ...): cabecalho 9000/4500, bits 560/560|1690, marca final. */
    static int[] pattern(int usercode, int scancode) {
        boolean[] b = bits(usercode, scancode);
        int[] p = new int[2 + 64 + 1];
        int k = 0;
        p[k++] = 9000; p[k++] = 4500;
        for (boolean x : b) { p[k++] = 560; p[k++] = x ? 1690 : 560; }
        p[k] = 560;
        return p;
    }

    /** Bloqueante (~1 s): rode fora da UI thread. Cada codigo 2x, ~100 ms entre quadros. */
    static void send(Context c) throws InterruptedException {
        ConsumerIrManager ir = (ConsumerIrManager) c.getSystemService(Context.CONSUMER_IR_SERVICE);
        if (ir == null || !ir.hasIrEmitter()) throw new IllegalStateException("Sem emissor infravermelho");
        for (int[] code : CODES) {
            int[] p = pattern(code[0], code[1]);
            for (int r = 0; r < 2; r++) { ir.transmit(FREQ, p); Thread.sleep(100); }
        }
    }
}
