# Repertório dos jogos (`data/decks/`)

Palavras e conteúdo dos jogos de palavras, em JSON estático. Ficam **só no repositório**:
não entram no binário do agente nem no bundle do painel. O navegador do anfitrião busca
na hora da partida pelo jsDelivr (CDN do GitHub, com CORS liberado):

    https://cdn.jsdelivr.net/gh/L1NDS0N/the-exorcist-beam@main/data/decks/index.json

Se o CDN falhar, o painel tenta `raw.githubusercontent.com`. O painel sorteia um monte
(até 600 cartas), manda só esse monte ao agente nas opções do jogo e o agente sorteia
dali sem repetir (saco sem reposição na sala; memória da família por baralho, que
segura ~80% do baralho). Sem rede e sem cache, o agente usa o baralho pequeno embutido.

## `index.json` (schema 1)

```json
{
  "schema": 1,
  "version": "hash curto de todos os hashes",
  "generated": "AAAA-MM-DD",
  "decks": [
    { "id": "animais", "title": "Animais", "games": ["megasenha", "rabisco"],
      "path": "animais.json", "count": 407, "levels": [120, 160, 127],
      "hash": "16 hex do sha256 do arquivo", "note": "opcional" }
  ]
}
```

- `games`: jogos que usam o baralho (`megasenha`, `duplas`, `infiltrado`, `rabisco`,
  `cadeia`, `quemsou`, `quiz`, `bomba`, `adedanha`).
- `levels`: quantas entradas de dificuldade 1, 2 e 3.
- `hash`: muda quando o conteúdo muda; o navegador guarda o baralho por esse hash.
- `note`: baralhos abaixo da meta de 500 entradas (curadoria em andamento).

## Baralho (`<id>.json`)

```json
{ "id": "animais", "title": "Animais", "entries": [
  { "w": "cachorro", "d": 1 },
  { "w": "bicho-preguiça", "d": 2, "alt": ["preguiça"] },
  { "w": "frozen", "d": 2, "hint": "Filme", "emoji": "❄️👸" }
] }
```

- `w`: a palavra (ou resposta). `d`: 1 fácil (do dia a dia), 2 médio, 3 difícil
  (rara, abstrata ou específica).
- `alt`: variantes que valem como a mesma resposta (e não se repetem entre si).
- `hint`: tema ou dica curta. `emoji`: o enigma do Quiz Relâmpago.

## Como gerar

    node scripts/decks/build.mjs            # curadoria + Wikidata/IBGE
    node scripts/decks/build.mjs --offline  # só a curadoria

A curadoria fica em `scripts/decks/curated/<id>.txt` (formato no topo do script).
Wikidata e IBGE só complementam, com filtro forte (só os mais populares). Conteúdo
original; nada de listas protegidas copiadas inteiras. Os JSON gerados são commitados.
