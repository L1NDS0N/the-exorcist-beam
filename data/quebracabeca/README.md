# data/quebracabeca — imagens do Quebra-cabeça Revelado

Só URLs, nada de binário. O navegador do anfitrião baixa `index.json` pelo jsDelivr
(`remote/web/src/lib/imagesets.ts`), escolhe as rodadas (sem repetir as últimas 400 no
mesmo navegador) e manda ao projetor imagem, nome e nomes aceitos. Além desta lista, o
jogo usa bandeiras (flagcdn + `data/quiz/paises.json`) e Pokémon (PokeAPI).

## index.json

- `schema`: 1. `versao`: mude sempre que editar.
- `categorias`: id → nome mostrado.
- `itens`: `{id, n, alt?, cat, d, img, credit}`
  - `n`: nome em pt-BR (a resposta certa); `alt`: outros nomes aceitos. A checagem ignora
    acento, maiúsculas e espaços e aceita 1 erro de digitação em nomes de 6+ letras; o
    anfitrião ainda pode aceitar um palpite na hora.
  - `d`: 1 fácil, 2 médio, 3 difícil.
  - `img`: https do Wikimedia Commons (`upload.wikimedia.org/wikipedia/commons/`) ou Noto
    Emoji (`fonts.gstatic.com/s/e/notoemoji/latest/<cp>/512.png`).
  - `credit`: autor e licença livre (CC BY, CC BY-SA, CC0, domínio público). Evite fotos
    cujo nome de arquivo apareça na tela; o celular dos jogadores nunca recebe a URL.
