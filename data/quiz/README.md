# data/quiz — repertório dos quizzes

Arquivos estáticos que **não vão para o projetor nem para o app web**: ficam só no
repositório. Na hora da partida, um celular da sala baixa o que precisa pelo jsDelivr
(`https://cdn.jsdelivr.net/gh/L1NDS0N/the-exorcist-beam@main/data/quiz/...`), guarda em
cache pela `versao` do `index.json` e manda ao projetor uma pergunta por vez
(`remote/web/src/lib/quizdata.ts`, jogos `bandeiras` e `escada` do agente).

Imagens são só URLs (nada de binário aqui): bandeiras do [flagcdn](https://flagcdn.com)
(por código ISO, sem chave) e, nas perguntas com imagem, Wikimedia Commons
(`upload.wikimedia.org`) com licença livre e crédito no campo `credit`. O agente só aceita
imagens desses dois hosts.

## Arquivos

- `index.json` — `schema`, `versao` (hash do conteúdo; mude-a sempre que editar),
  `paises` e a lista de categorias de `perguntas/`.
- `paises.json` — `continentes` (id → nome) e `paises`: `c` (ISO 3166-1 alfa-2, minúsculo,
  como no flagcdn), `n` (nome em pt-BR), `cap` (capital), `ct` (continente: `af`, `amn`,
  `ams`, `as`, `eu`, `oc`), `d` (1 famoso, 2 médio, 3 obscuro), `alt` (outros nomes aceitos
  do país) e `capAlt` (outros nomes aceitos da capital).
- `perguntas/<categoria>.json` — `{categoria, nome, perguntas: [...]}`; cada pergunta tem
  `id` (estável e único: é a chave da não repetição), `d` (dificuldade 1–5), `q`
  (enunciado) e `a` (4 opções, **a primeira é a certa**; o projetor embaralha).
  Opcionais: `img` (URL https do Wikimedia) e `credit` (autor e licença).

## Regras

- Perguntas originais, em pt-BR, conferidas. Nada copiado de bancos de perguntas de
  programas de TV ou livros.
- Não troque o `id` de uma pergunta existente; pergunta nova recebe o próximo número.
- Depois de editar, rode `node data/quiz/versao.mjs` (recalcula `total` e `versao`; o teste
  `remote/web/src/lib/quizdata.test.ts` confere o formato e as contagens).
