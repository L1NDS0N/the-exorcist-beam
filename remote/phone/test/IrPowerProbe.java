package io.exorcist.beam;
/** Acesso de teste as funcoes puras de IrPower (package-private). */
public final class IrPowerProbe {
    public static String bits(int u, int s) { StringBuilder b = new StringBuilder(); for (boolean v : IrPower.bits(u, s)) b.append(v ? '1' : '0'); return b.toString(); }
    public static int[] pattern(int u, int s) { return IrPower.pattern(u, s); }
}
