# Imagens do Stop de Imagens (`data/stop-imagens/`)

Fotos cheias de coisas para o **Stop de Imagens** (#108). Nada de binário no repositório:
cada entrada aponta para a miniatura de 1280 px no `upload.wikimedia.org`, com autor e
licença (todas de "Quality images" do Wikimedia Commons, licenças livres). O navegador do
anfitrião busca este índice pelo jsDelivr e manda ao agente só as imagens da partida.

## `index.json` (schema 1)

```json
{ "schema": 1, "version": "12 hex do sha256 das imagens", "images": [
  { "id": "slug", "title": "Banca de frutas", "cat": "feira",
    "url": "https://upload.wikimedia.org/wikipedia/commons/thumb/...", "page": "https://commons.wikimedia.org/wiki/File:...",
    "author": "Nome", "license": "CC BY-SA 4.0" }
] }
```

- O agente só aceita `url` começando com `https://upload.wikimedia.org/`.
- O telão mostra título, autor e licença (atribuição exigida pelas licenças CC BY/BY-SA).
- Para incluir imagens: escolha fotos com muitos objetos visíveis, copie a URL da
  miniatura 1280px, a página do arquivo, autor e licença, e mude `version`.
