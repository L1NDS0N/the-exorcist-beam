# data/mentira — repertório do Mentira Convincente

Arquivo estático baixado pelo celular de quem cria a partida via jsDelivr
(`remote/web/src/lib/repertorio.ts`), com cache pela `versao`. Mude a `versao` sempre que editar.

- `palavras` — `{q: palavra rara do português, a: definição verdadeira e curta}`. Confira no
  dicionário antes de incluir. O anfitrião também pode buscar outras no Dicionário Aberto.
- `fatos` — `{q: tema, a: fato curioso verdadeiro}` (os jogadores inventam fatos falsos do tema).
- `manchetes` — começos de manchete para completar.
- `engracadas` — perguntas para a resposta mais engraçada.

Texto original em pt-BR, para toda a família. O projetor tem uma reserva pequena
(`mtReserve` em `agent/internal/games/mentira.go`) para quando não houver rede.
