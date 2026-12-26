package io.exorcist.beam;

import android.app.Activity;
import com.android.billingclient.api.AcknowledgePurchaseParams;
import com.android.billingclient.api.BillingClient;
import com.android.billingclient.api.BillingClient.BillingResponseCode;
import com.android.billingclient.api.BillingClientStateListener;
import com.android.billingclient.api.BillingFlowParams;
import com.android.billingclient.api.BillingResult;
import com.android.billingclient.api.PendingPurchasesParams;
import com.android.billingclient.api.ProductDetails;
import com.android.billingclient.api.Purchase;
import com.android.billingclient.api.PurchasesUpdatedListener;
import com.android.billingclient.api.QueryProductDetailsParams;
import com.android.billingclient.api.QueryPurchasesParams;
import java.util.Collections;
import java.util.List;
import java.util.function.Consumer;
import org.json.JSONException;
import org.json.JSONObject;

/**
 * Versao da Google Play: licenca de apoiador (#16), compra unica. Quem confere a assinatura e guarda e o
 * projetor; aqui a compra so e confirmada no Google depois que o painel avisa que ele guardou (done).
 * Sem essa confirmacao em 3 dias o Google devolve o dinheiro. Tudo roda na thread da tela.
 */
final class Shop implements PurchasesUpdatedListener {
    private static final String PRODUCT = "apoiador"; // o mesmo de internal/license, no agente

    private final Activity a;
    private final Consumer<String> news; // JSON para window.onBeamPlay
    private final BillingClient client;
    private ProductDetails product;
    private Purchase bought;

    static Shop open(Activity a, Consumer<String> news) { return new Shop(a, news); }

    private Shop(Activity a, Consumer<String> news) {
        this.a = a;
        this.news = news;
        client = BillingClient.newBuilder(a).setListener(this)
                .enablePendingPurchases(PendingPurchasesParams.newBuilder().enableOneTimeProducts().build())
                .enableAutoServiceReconnection().build();
    }

    /** O painel abriu: manda o preco e a compra que ja existir (outro celular da conta, projetor novo, app fechado no meio). */
    void check() {
        connected(false, () -> {
            details(false, () -> { });
            purchases(false);
        });
    }

    /** Voltou para o app: um pagamento pendente pode ter sido concluido fora dele. */
    void resume() { if (client.isReady()) purchases(false); }

    void buy() {
        connected(true, () -> details(true, () -> {
            BillingResult r = client.launchBillingFlow(a, BillingFlowParams.newBuilder().setProductDetailsParamsList(Collections.singletonList(
                    BillingFlowParams.ProductDetailsParams.newBuilder().setProductDetails(product).build())).build());
            if (r.getResponseCode() == BillingResponseCode.ITEM_ALREADY_OWNED) purchases(true);
            else if (r.getResponseCode() != BillingResponseCode.OK) error("A Google Play não abriu a compra");
        }));
    }

    /** O projetor guardou a compra: confirma no Google. Se falhar, a proxima abertura do painel tenta de novo. */
    void done(String data) {
        Purchase p = bought;
        if (p == null || p.isAcknowledged() || !p.getOriginalJson().equals(data)) return;
        client.acknowledgePurchase(AcknowledgePurchaseParams.newBuilder().setPurchaseToken(p.getPurchaseToken()).build(), r -> { });
    }

    void close() { client.endConnection(); }

    @Override public void onPurchasesUpdated(BillingResult r, List<Purchase> l) {
        ui(() -> {
            switch (r.getResponseCode()) {
                case BillingResponseCode.OK: if (l != null) tell(l); break;
                case BillingResponseCode.USER_CANCELED: say("canceled", true); break;
                case BillingResponseCode.ITEM_ALREADY_OWNED: purchases(true); break;
                default: error("A compra não foi concluída. Nada foi cobrado agora");
            }
        });
    }

    private void connected(boolean loud, Runnable then) {
        if (client.isReady()) { then.run(); return; }
        client.startConnection(new BillingClientStateListener() {
            @Override public void onBillingSetupFinished(BillingResult r) {
                ui(() -> {
                    if (r.getResponseCode() == BillingResponseCode.OK) then.run();
                    else if (loud) error("Sem acesso à Google Play neste celular");
                });
            }
            @Override public void onBillingServiceDisconnected() { }
        });
    }

    private void details(boolean loud, Runnable then) {
        if (product != null) { then.run(); return; }
        client.queryProductDetailsAsync(QueryProductDetailsParams.newBuilder().setProductList(Collections.singletonList(
                QueryProductDetailsParams.Product.newBuilder().setProductId(PRODUCT).setProductType(BillingClient.ProductType.INAPP).build())).build(),
                (r, res) -> ui(() -> {
                    List<ProductDetails> l = res.getProductDetailsList();
                    if (r.getResponseCode() != BillingResponseCode.OK || l.isEmpty()) {
                        if (loud) error("A licença não está disponível na Google Play agora");
                        return;
                    }
                    product = l.get(0);
                    ProductDetails.OneTimePurchaseOfferDetails o = product.getOneTimePurchaseOfferDetails();
                    if (o != null) say("price", o.getFormattedPrice());
                    then.run();
                }));
    }

    private void purchases(boolean loud) {
        client.queryPurchasesAsync(QueryPurchasesParams.newBuilder().setProductType(BillingClient.ProductType.INAPP).build(),
                (r, l) -> ui(() -> {
                    if (r.getResponseCode() == BillingResponseCode.OK && tell(l)) return;
                    if (loud) error("A Google Play não mostrou a sua compra. Tente de novo em instantes");
                }));
    }

    private boolean tell(List<Purchase> l) {
        for (Purchase p : l) {
            if (!p.getProducts().contains(PRODUCT)) continue;
            if (p.getPurchaseState() == Purchase.PurchaseState.PENDING) { say("pending", true); return true; }
            if (p.getPurchaseState() != Purchase.PurchaseState.PURCHASED) continue;
            bought = p;
            try {
                say("purchase", new JSONObject().put("data", p.getOriginalJson()).put("signature", p.getSignature()).put("confirmed", p.isAcknowledged()));
            } catch (JSONException e) { throw new IllegalStateException(e); }
            return true;
        }
        return false;
    }

    private void error(String msg) { say("error", msg); }

    private void say(String key, Object v) {
        try { news.accept(new JSONObject().put(key, v).toString()); }
        catch (JSONException e) { throw new IllegalStateException(e); }
    }

    private void ui(Runnable r) { a.runOnUiThread(() -> { if (!a.isDestroyed()) r.run(); }); }
}
