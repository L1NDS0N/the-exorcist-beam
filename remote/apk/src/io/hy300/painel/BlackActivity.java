package io.hy300.painel;

import android.app.Activity;
import android.graphics.Color;
import android.os.Bundle;
import android.view.KeyEvent;
import android.view.MotionEvent;
import android.view.View;
import android.view.WindowManager;

/**
 * "Apagar a luz" deste projetor: tela preta em tela cheia, com o sistema e a rede no ar.
 * (Neste firmware o sono profundo as vezes trava e, com o sistema acordado, a lampada nao volta.)
 * Qualquer botao do controle ou toque fecha e volta para o que estava na tela.
 */
public class BlackActivity extends Activity {
    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        View v = new View(this);
        v.setBackgroundColor(Color.BLACK);
        v.setSystemUiVisibility(View.SYSTEM_UI_FLAG_FULLSCREEN | View.SYSTEM_UI_FLAG_HIDE_NAVIGATION | View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY);
        setContentView(v);
        WindowManager.LayoutParams lp = getWindow().getAttributes();
        lp.screenBrightness = 0f; // o minimo que o hardware aceitar
        getWindow().setAttributes(lp);
    }

    @Override public boolean onKeyDown(int code, KeyEvent e) {
        if (code == KeyEvent.KEYCODE_VOLUME_UP || code == KeyEvent.KEYCODE_VOLUME_DOWN || code == KeyEvent.KEYCODE_VOLUME_MUTE) return super.onKeyDown(code, e);
        finish();
        return true;
    }

    @Override public boolean onTouchEvent(MotionEvent e) {
        if (e.getAction() == MotionEvent.ACTION_UP) finish();
        return true;
    }

    @Override protected void onNewIntent(android.content.Intent i) {
        super.onNewIntent(i);
        if ("off".equals(i.getStringExtra("cmd"))) finish();
    }
}
