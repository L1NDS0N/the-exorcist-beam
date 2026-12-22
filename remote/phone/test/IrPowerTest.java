// Teste do montador de padrao NEC. Rode: bash test/run.sh
import io.exorcist.beam.IrPowerProbe;
public class IrPowerTest {
    static void eq(String a, String b) { if (!a.equals(b)) throw new AssertionError(a + " != " + b); }
    public static void main(String[] x) {
        // usercode 0xFF00, POWER 0x57: no ar = 11111111 00000000 01010111 10101000
        eq(IrPowerProbe.bits(0xFF00, 0x57), "11111111000000000101011110101000");
        eq(IrPowerProbe.bits(0x1DCC, 0xFF), "00011101110011001111111100000000");
        int[] p = IrPowerProbe.pattern(0xFF00, 0x57);
        if (p.length != 67 || p[0] != 9000 || p[1] != 4500 || p[2] != 560 || p[3] != 1690 || p[66] != 560) throw new AssertionError("timing");
        int sum = 0; for (int v : p) sum += v;
        if (sum <= 0 || sum > 80000) throw new AssertionError("duracao " + sum);
        System.out.println("ok");
    }
}
