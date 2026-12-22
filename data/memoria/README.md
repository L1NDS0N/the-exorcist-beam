# data/memoria — temas extras do Jogo da Memória

Só URLs, nada de binário. O navegador do anfitrião baixa `index.json` pelo jsDelivr
(`remote/web/src/lib/imagesets.ts`), sorteia as figuras e manda ao projetor só as URLs da
partida. Sem rede, o jogo segue com os temas fixos do código: emojis Noto (CC BY 4.0),
bandeiras do flagcdn (países de `data/quiz/paises.json`), Pokémon (arte oficial pelo
repositório de sprites do PokeAPI) e pratos do TheMealDB (API aberta, sem chave).

O projetor só aceita imagens https de `fonts.gstatic.com/s/e/notoemoji/`, `flagcdn.com`,
`upload.wikimedia.org/wikipedia/commons/`, `raw.githubusercontent.com/PokeAPI/sprites/` e
`www.themealdb.com/images/` (`GameImageOK` no agente).

## index.json

- `schema`: 1. `versao`: mude sempre que editar (o cache é por versão).
- `temas`: `{id, nome, credit, itens: [{img, label}]}`. Cada tema precisa de pelo menos 8
  figuras diferentes (grade 4×4); 18 libera a 6×6. Fotos do Wikimedia Commons só com
  licença livre e o autor/licença em `credit` (ou no tema, se for um autor só).
