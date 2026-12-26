package io.exorcist.beam;

import android.app.Activity;
import java.util.function.Consumer;

/** Versao do GitHub: sem loja e sem biblioteca do Google. A versao com compra fica em play/. */
final class Shop {
    static Shop open(Activity a, Consumer<String> news) { return null; }
    void check() { }
    void resume() { }
    void buy() { }
    void done(String data) { }
    void close() { }
}
