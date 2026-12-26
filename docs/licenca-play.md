# Licença de apoiador pela Google Play

Compra única, feita no app do celular e válida para o projetor todo. É um agradecimento com lembrete, não uma trava: nenhuma função do painel depende dela.

```mermaid
sequenceDiagram
  participant P as Painel (no app da loja)
  participant G as Google Play
  participant A as Agente (projetor)
  P->>G: comprar "apoiador"
  G-->>P: compra + assinatura do Google
  P->>A: POST /api/license
  A->>A: confere a assinatura com a chave pública do app
  A-->>P: guardada em license.json
  P->>G: confirma a compra
```

- **Sem servidor nosso.** O projetor confere a assinatura sozinho, até sem internet. Em troca, ele não fica sabendo de um reembolso.
- **Confirmação só depois de guardar.** Se o projetor não guardar em 3 dias, o Google devolve o dinheiro.
- **Outro projetor:** abrir o painel dele no mesmo celular leva a licença junto.
- **iPhone e computador** não compram, mas aproveitam a licença comprada por um celular Android da casa.
- **Sem a chave** (`PLAY_LICENSE_KEY`), o painel não mostra nada sobre licença.
- **Lembrete:** a partir do segundo dia de uso, no máximo uma vez por dia em cada navegador. O administrador adia por 30 dias; convidados não veem.

## Duas versões do app do celular

| | GitHub | Google Play |
|---|---|---|
| Compilação | `remote/phone/build.sh`, sem Gradle | Gradle em `remote/phone/play` |
| Arquivo | APK | AAB |
| Alvo | Android 11 | Android 16, exigido pela loja |
| Compra | não tem | `Shop.java`, com a biblioteca do Google |

O workflow `celular` compila as duas em todo PR que mexe no app. Rodado à mão ou numa tag `v*`, ele também assina o AAB e o deixa como artefato.

## Passos de quem publica

1. Criar a conta no Play Console (taxa única de US$ 25) e o perfil de pagamentos.
2. Criar o app `io.exorcist.beam`. Na assinatura de apps, enviar a chave que já assina o APK do GitHub se as duas versões devem se atualizar entre si; com a chave gerada pelo Google, quem tem o APK precisa desinstalar antes.
3. Rodar o workflow `celular`, baixar o AAB e enviar para o **teste interno**.
4. Preencher a página da loja, a política de privacidade e as declarações: captura de tela em primeiro plano, microfone e câmera.
5. Em **Monetizar > Produtos**, criar o produto único com o id `apoiador`, preço de R$ 7,00, e ativar.
6. Em **Configuração de monetização**, copiar a chave pública de licenciamento para a variável `PLAY_LICENSE_KEY` do repositório (Settings > Secrets and variables > Actions > Variables).
7. Adicionar a própria conta como testadora de licença, gerar a release do agente e testar a compra sem cobrança.
8. Conta pessoal criada depois de 13/11/2023: teste fechado com 12 pessoas por 14 dias seguidos antes de publicar.

O preço do painel vem da loja: para mudar, basta alterar no Play Console.
