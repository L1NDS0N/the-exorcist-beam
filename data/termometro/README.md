# Réguas do Termômetro (`data/termometro/`)

Pares de extremos para o jogo **Termômetro** (issue #108): o telão mostra uma régua
entre os dois (ex.: *Frio ↔ Quente*), quem dá a dica vê um ponto secreto e a sala tenta
acertar onde ele está.

Como os outros repertórios, fica **só no repositório**: o navegador do anfitrião baixa
pelo jsDelivr (com `raw.githubusercontent.com` de reserva), guarda no localStorage pela
versão, sorteia algumas dezenas e manda só elas ao agente nas opções da partida. Sem
rede e sem cache, o agente usa as ~30 réguas embutidas em `termometro.go`. A IA do
anfitrião também pode gerar réguas novas na hora (opções do jogo).

- `index.json`: `{ schema, versao, arquivo, total }`; `versao` é o hash do conteúdo.
- `reguas.json`: `{ "reguas": [["Frio", "Quente"], ...] }`, sempre do "menos" para o "mais"
  (o primeiro fica na ponta esquerda). Cada lado curto (até ~28 letras), sem números.

Depois de editar: `node data/termometro/versao.mjs` (valida e atualiza o `index.json`).
