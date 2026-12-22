# Análise de UX do painel (issue #35)

Análise feita com o agente em modo simulado (`hy300d -fake-device`) e o painel embutido. As capturas foram tiradas com Playwright no Pixel 7 (celular) e em 1366×800 (desktop). Elas estão em `img/atual/` como `celular-*.png` e `pc-*.png`. As propostas visuais, no formato antes e depois, estão em `img/proposta-*.png`. O HTML dos mockups fica em `mockups/`.

Como refazer as capturas:
1. Copie `scripts/ux-shots.spec.ts` para `remote/web/e2e/`.
2. Rode `npm run build`.
3. Rode `PW_PORT=8471 npx playwright test ux-shots`.
4. Para gerar as propostas, rode `node render.mjs ../../docs/ux/mockups` a partir de `remote/web`.

Prioridade: **P1** é para fazer primeiro, por ser mais visível ou mais barato. **P2** vem em seguida. **P3** é polimento.

## Problemas transversais

| Tema | Problema | Proposta |
|---|---|---|
| Hierarquia | Cada tela é uma pilha de cards de mesmo peso. A ação principal disputa atenção com textos de ajuda. | Deixar um card principal por tela e rebaixar o resto: cards recolhíveis ou links. |
| Densidade (celular) | A fonte e os botões em largura total geram muita rolagem. Enviar mídia tem 3 cards antes do player. | Usar botões de largura total só para a ação principal. As secundárias viram botões de ícone ou chips. |
| Consistência | O `.seg` é usado ao mesmo tempo como abas de página (Ao vivo/Enviar mídia), filtro (Meus apps/Sistema) e abas internas (Perfil). | Usar `Tabs` (#32) para navegação e chips para filtros. Tirar o `.seg` do papel de abas. |
| Toque | Os atalhos do Início têm ícone de 14px e texto cinza. O FAB do controle cobre conteúdo, como o botão de velocidade do player. | Alvos com no mínimo 44px. Reservar `padding-bottom` para o FAB e a barra inferior, ou esconder o FAB enquanto houver rolagem. |
| Barra inferior | Tem 7 itens no celular (Usuários incluído). Programar só aparece no desktop. | Deixar 5 itens: Início, Espelho, Apps, Jogos e Mais. Monitor, Config e Usuários entram em "Mais". |
| Estados vazios | Mensagens em texto solto, como "Nenhum pedido ainda." e "O ranking aparece depois…". | Usar um componente `Empty`: ícone, frase e ação sugerida. |
| Acessibilidade | Contraste baixo no texto `.muted` sobre o gradiente. O chip "luz apagada" quebra em 2 linhas. | Contraste de pelo menos 4.5:1 e chips de uma linha. |
| Desktop | A coluna direita (controle) se repete em todas as telas e espreme o conteúdo, que fica em ~820px com muito vazio embaixo. | Permitir recolher o painel lateral e lembrar a escolha. |

## 1. Espelho › Enviar mídia (player)

![antes/depois](img/proposta-player.png)

Problemas:
- O player aparece **depois** de Câmera, Compartilhar tela e Enviar mídia. No celular, ele fica fora da primeira dobra.
- Volume extra e Equalizador ocupam faixas inteiras, rotuladas.
- Com rolagem, o FAB cobre o botão de velocidade (`1×`).
- O tempo fica em linha separada, e só o total é mostrado. Não há capa nem posição na fila.
- Câmera e Compartilhar tela são transmissões "ao vivo", mas estão na aba "Enviar mídia".
- Estado vazio: sem mídia, não há player nem dica.
- A fila repete o ícone ▶ duas vezes por linha (marcador e botão).

Propostas:
- **P1:** quando há mídia, o player vai para o topo da aba, com capa, título e "Fila N de M".
- **P1:** barra de progresso na largura do card, tempo colado nela, tempo restante à direita.
- **P1:** velocidade e EQ viram chips compactos (toque alterna, toque longo abre menu). O volume extra vira uma rampa triangular na mesma linha.
- **P1:** reservar espaço para o FAB.
- **P2:** juntar arquivo e link num único campo "Adicionar".
- **P2:** mover Câmera e Compartilhar tela para "Ao vivo".
- **P2:** fila com miniatura e arrastar para reordenar. O marcador da linha atual é um ícone de onda, não ▶.

## 2. Início (controle)

![antes/depois](img/proposta-inicio.png)

Problemas:
- 8 atalhos minúsculos em grade de 4×2.
- O botão "Estatísticas" fica sob a barra inferior e se repete no desktop.
- O "now playing" tem um select "a cada 1 min" em destaque, sendo um ajuste raro.
- Os apps viram cards grandes sem ícone real (placeholder colorido).

Propostas:
- **P1:** atalhos como chips de 44px, até 4 visíveis, mais um "Mais".
- **P1:** tirar Estatísticas do Início.
- **P2:** intervalo do print num menu ⋯ do card.
- **P2:** apps numa faixa de ícones com "ver todos".
- **P3:** chip de luz em uma linha.

## 3. Espelho › Ao vivo

Problemas:
- A área grande diz "Toque para ver ao vivo", e o aviso de consumo fica em texto miúdo fora do card.
- Não há controles sobre o vídeo: tela cheia, qualidade, parar.

Propostas:
- **P2:** sobreposição de controles: parar, tela cheia e qualidade.
- **P2:** aviso no ⓘ.
- **P2:** cartões "Câmera" e "Compartilhar tela" ao lado, como fontes alternativas.

## 4. Monitor

Problemas:
- A aba Desempenho é um card quase vazio, com um botão "Estatísticas" que repete o do controle.
- A ação exige um clique a mais sem necessidade.

Propostas:
- **P1:** a aba já abre medindo, porque abrir a aba é o consentimento. O botão vira "Pausar medição".
- **P2:** skeleton dos gráficos enquanto carrega.

## 5. Apps

Problemas:
- O filtro "Meus apps/Sistema" usa `.seg` com o mesmo visual das abas acima.
- Cards grandes com o nome do pacote truncado.
- Sem ações visíveis: abrir, parar, desinstalar.

Propostas:
- **P2:** filtro como chips.
- **P2:** grade mais densa (ícone + nome). O pacote vai para a tela de detalhe.
- **P2:** menu ⋯ por app.
- **P3:** busca fixa no topo ao rolar.

## 6. Jogos

Problemas:
- "Abrir uma sala" em largura total, mas sem lista de jogos. O usuário não sabe o que vai jogar.
- O ranking vazio é texto solto.

Propostas:
- **P2:** grade de jogos com capa, em que tocar abre a sala já com o jogo.
- **P2:** "Entrar com código" como ação secundária.
- **P3:** estado vazio do ranking com ícone de troféu.

## 7. Config

![antes/depois](img/proposta-config.png)

Problemas:
- Atalhos do controle: 10 linhas, cada uma com checkbox e ↑↓, ou seja, 20 alvos pequenos.
- As 6 abas de Config disputam espaço no celular.

Propostas:
- **P1:** chips arrastáveis, separando ativos e disponíveis, com prévia do controle.
- **P2:** "Restaurar padrão" como link secundário.
- **P2:** no celular, as abas viram uma lista de seções no padrão de ajustes do Android.

## 8. Usuários

![antes/depois](img/proposta-usuarios.png)

Problemas:
- Contas como uma linha de texto ("teste · admin · root · 8 sessão(ões)"), sem ações.
- O formulário de novo usuário fica sempre aberto.
- Autocadastro: "Ligado" + botão "Desligar". O estado é lido pelo botão.
- Estado vazio sem destaque.

Propostas:
- **P1:** lista com avatar, papel e menu ⋯ (senha, sessões, remover).
- **P1:** "+ Novo usuário" abre um diálogo.
- **P2:** autocadastro como interruptor.
- **P2:** estado vazio com ícone.

## 9. Chats

Problemas:
- No desktop, a lista de conversas e a conversa competem com a coluna do controle.
- As reações rápidas (👍 😂 ⏸) parecem botões grandes.
- O aviso de privacidade fica dentro da área de mensagens.

Propostas:
- **P2:** reações como chips pequenos acima do campo.
- **P2:** aviso no ⓘ.
- **P3:** recolher a coluna do controle nesta tela.

## 10. Perfil

Problemas:
- Card grande com muito vazio. "Salvar" fica longe dos campos e aparece cinza sem explicar por quê.
- As abas internas usam `.seg`.

Propostas:
- **P2:** "Salvar" logo abaixo dos campos, ativo só quando algo mudou, com o texto "Sem alterações" quando estiver desativado.
- **P2:** abas via `Tabs sub`.
- **P3:** trocar a foto tocando no avatar.

## Ordem sugerida de implementação
1. Player (P1 inteiro).
2. Espaço para o FAB e alvos de 44px.
3. Usuários.
4. Atalhos de Config.
5. Barra inferior com 5 itens.
6. Componente `Empty`.
7. Demais P2.
