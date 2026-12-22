# Banco do Três Pistas

Palavras secretas com três pistas em frase, escritas para o jogo Três Pistas
(`remote/agent/internal/games/pistas.go`). O navegador do anfitrião baixa estes
arquivos pelo jsDelivr
(`https://cdn.jsdelivr.net/gh/L1NDS0N/the-exorcist-beam@main/data/pistas/`),
guarda no localStorage pela `version` do `index.json` e manda a lista ao projetor
quando a partida começa. Sem rede, usa o cache ou a reserva embutida em
`remote/web/src/lib/pistas.ts`.

## Formato

`index.json`: `{ "version": N, "files": ["animais.json", ...] }`. Suba `version`
sempre que mudar qualquer arquivo, senão os navegadores ficam com o cache antigo.

Cada arquivo é uma lista de:

```json
{ "w": "Banana", "alt": ["bananas"], "d": 1, "cat": "comidas",
  "pistas": ["É escorregadio.", "Vem em penca na feira.", "Macaco descasca antes de comer."] }
```

- `w`: a resposta. `alt`: outras respostas aceitas (opcional).
- `d`: 1 fácil, 2 médio, 3 difícil.
- `pistas`: três frases curtas (até 12 palavras), da mais enganosa à mais clara.
  Valem 10, 6 e 3 pontos.

## Regras de qualidade

- Pista 1: ambígua, com duplo sentido ou propriedade que serve para muitas
  respostas. Nada de pronome ou artigo que denuncie gênero ou número da resposta
  (ela, dele, essa, um, uma...), nada do clichê mais óbvio.
  Ruim (banana): "Tem gente que escorrega nela." Bom: "É escorregadio."
- Pista 2: estreita o campo, mas ainda serve para várias respostas.
- Pista 3: clara, mas sem ser a definição de dicionário.
- Em nenhuma pista: a palavra, a mesma raiz, nem o nome da categoria (fruta,
  animal, objeto, lugar...).

O teste `remote/web/src/lib/pistas.test.ts` confere essas regras (as que dá para
checar automaticamente), as repetidas e o `index.json`. A mesma validação filtra
as pistas geradas pela IA.
