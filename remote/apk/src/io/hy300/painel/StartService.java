package io.hy300.painel;

import android.accessibilityservice.AccessibilityService;
import android.view.accessibility.AccessibilityEvent;

/**
 * Gatilho de boot. Neste firmware (low_ram + mem_optimise da Rockchip) o Android descarta o
 * BOOT_COMPLETED para apps de terceiros. Servicos de acessibilidade, porem, sao ligados pelo
 * proprio sistema ao iniciar. Este nao le a tela nem recebe eventos (sem tipos de evento,
 * sem acesso ao conteudo das janelas): so pede para subir o agente, igual ao BootReceiver.
 */
public class StartService extends AccessibilityService {
    @Override protected void onServiceConnected() {
        if (BootReceiver.bootEnabled(this)) new Thread(() -> BootReceiver.startAgent()).start();
    }
    @Override public void onAccessibilityEvent(AccessibilityEvent e) { }
    @Override public void onInterrupt() { }
}
