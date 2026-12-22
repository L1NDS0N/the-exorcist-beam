package io.hy300.painel;

import android.app.Activity;
import android.content.Intent;
import android.os.Bundle;
import android.view.WindowManager;

/**
 * Aviso em tela propria. Reserva: o agente prefere o AlertService (sobreposicao), porque trocar
 * de activity faz o firmware matar o app que estava na frente. Ver AlertCard.
 */
public class AlertActivity extends Activity {
    private AlertCard card;

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        card = new AlertCard(this, this::finish);
        show(getIntent());
    }

    @Override protected void onNewIntent(Intent i) { super.onNewIntent(i); show(i); }

    private void show(Intent in) {
        if (!AlertCard.valid(in)) { finish(); return; }
        setContentView(card.build(in));
        if (card.first != null) card.first.requestFocus();
    }

    @Override public void onBackPressed() { card.answer(0); }

    @Override protected void onDestroy() { card.stop(); super.onDestroy(); }
}
