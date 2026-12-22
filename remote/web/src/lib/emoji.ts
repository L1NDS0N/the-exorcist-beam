/**
 * Noto Animated Emoji (Google, CC BY 4.0, sem chave): só codepoints e nomes em PT para a busca.
 * A imagem vem direto do navegador; o projetor guarda só a URL escolhida.
 */
export const NOTO_CREDIT = 'Emojis animados: Noto Emoji, Google, licença CC BY 4.0'
export const NOTO_LICENSE = 'https://creativecommons.org/licenses/by/4.0/'

const raw: Record<string, string> = {
  "Rostos": "1f600 sorrindo feliz;1f603 alegre;1f604 risonho;1f601 sorrisao;1f606 gargalhada;1f605 suando nervoso;1f602 chorando de rir;1f923 rolando de rir;1f60a corado fofo;1f607 anjo;1f642 sorriso leve;1f643 de cabeca para baixo;1f609 piscando;1f60d apaixonado olhos coracao;1f970 amor coracoes;1f618 beijo;1f60b delicia lingua;1f61b lingua;1f61c piscando lingua;1f92a maluco;1f911 dinheiro;1f917 abraco;1f92d ops;1f92b silencio;1f914 pensando;1f910 boca fechada;1f928 desconfiado;1f610 neutro;1f611 sem expressao;1f60f malicioso;1f612 entediado;1f644 revirando olhos;1f62c careta;1f60c aliviado;1f614 pensativo;1f62a sono;1f634 dormindo;1f637 mascara doente;1f912 febre;1f922 enjoado;1f92e vomitando;1f927 espirro;1f975 calor;1f976 frio;1f974 tonto;1f635 atordoado;1f92f cabeca explodindo;1f920 cowboy;1f973 festa;1f60e oculos escuros legal;1f913 nerd;1f9d0 monoculo;1f615 confuso;1f61f preocupado;1f62e surpreso;1f632 espantado;1f633 envergonhado;1f97a pidao;1f626 chocado;1f628 medo;1f630 ansioso;1f625 triste aliviado;1f622 chorando;1f62d chorando muito;1f631 gritando susto;1f616 confuso;1f623 perseverante;1f61e decepcionado;1f613 suor;1f629 cansado;1f62b exausto;1f971 bocejo;1f624 bufando;1f621 bravo;1f620 zangado;1f92c palavrao;1f608 diabinho;1f480 caveira;1f4a9 coco;1f921 palhaco;1f479 ogro;1f47b fantasma;1f47d alien;1f916 robo;1f63a gato feliz;1f639 gato rindo;1f63b gato apaixonado;1f640 gato assustado",
  "Gestos": "1f44b tchau acenando;1f44c ok;1f90c italiano;270c paz vitoria;1f91e dedos cruzados sorte;1f918 rock;1f919 me liga;1f448 esquerda;1f449 direita;1f446 cima;1f447 baixo;1f44d joinha curtir;1f44e nao curti;270a punho;1f44a soco;1f44f palmas;1f64c celebrando;1f450 maos abertas;1f932 oferecendo;1f91d aperto de mao;1f64f por favor obrigado reza;1f4aa forte musculo;1f9e0 cerebro;1f440 olhos;1f441 olho",
  "Coracoes": "2764 coracao vermelho amor;1f9e1 coracao laranja;1f49b coracao amarelo;1f49a coracao verde;1f499 coracao azul;1f49c coracao roxo;1f5a4 coracao preto;1f90d coracao branco;1f494 coracao partido;1f495 dois coracoes;1f496 coracao brilhante;1f497 coracao crescendo;1f498 flechado cupido;1f49d presente coracao;1f4af cem;1f4a5 explosao;1f4ab tontura estrela;1f4ac fala balao",
  "Animais": "1f648 nao vejo;1f649 nao ouco;1f64a nao falo;1f431 gato;1f981 leao;1f984 unicornio;1f42e vaca;1f423 pintinho;1f427 pinguim;1f426 passaro;1f985 aguia;1f989 coruja;1f438 sapo;1f422 tartaruga;1f40d cobra;1f996 dinossauro;1f433 baleia;1f42c golfinho;1f41f peixe;1f419 polvo;1f980 caranguejo;1f40c caracol;1f98b borboleta;1f41d abelha;1f41e joaninha;1f577 aranha;1f43c panda;1f98a raposa",
  "Comida": "1f34e maca;1f349 melancia;1f347 uva;1f353 morango;1f34d abacaxi;1f951 abacate;1f33d milho;1f354 hamburguer;1f355 pizza;1f32d cachorro quente;1f32e taco;1f37f pipoca;1f369 rosquinha donut;1f36a biscoito;1f382 bolo aniversario;1f37b brinde cervejas;1f377 vinho;1f379 drink;2615 cafe;1f9cb cha bolha",
  "Festa e jogos": "1f389 festa confete;1f38a confete;1f388 balao;1f381 presente;1f386 fogos;2728 brilho;1f3c6 trofeu;1f947 medalha ouro;26bd futebol;1f3c0 basquete;1f3b2 dado;1f3af alvo;1f3b0 caca niquel;1f3b8 guitarra;1f3b6 musica notas;1f3ac claquete filme;1f4fa tv;1f4f8 camera;1f4a1 ideia lampada",
  "Natureza e clima": "1f525 fogo;2b50 estrela;1f31f estrela brilhante;1f308 arco iris;1f31e sol sorrindo;26a1 raio;2744 neve floco;26c4 boneco de neve;1f30a onda;1f4a7 gota;1f340 trevo sorte;1f339 rosa;1f337 tulipa;1f335 cacto;1f383 abobora halloween;1f30d terra mundo;1f680 foguete;1f6f8 disco voador;1f47e invasor espacial",
}

export type Emoji = { cp: string; name: string; cat: string }
export const emojis: Emoji[] = Object.entries(raw).flatMap(([cat, list]) =>
  list.split(';').map((it) => { const i = it.indexOf(' '); return { cp: it.slice(0, i), name: it.slice(i + 1), cat } }))
export const emojiCats = Object.keys(raw)

/** Sequências: codepoints unidos por "_", sem o seletor fe0f. */
export const notoUrl = (cp: string) => `https://fonts.gstatic.com/s/e/notoemoji/latest/${cp.toLowerCase().split(/[_\s-]+/).filter((x) => x !== 'fe0f').join('_')}/512.webp`

const fold = (s: string) => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase()
/** Busca por nome (sem acento); vazio = a categoria. */
export function findEmojis(q: string, cat?: string): Emoji[] {
  const t = fold(q.trim())
  if (t) return emojis.filter((e) => fold(e.name).includes(t))
  return emojis.filter((e) => !cat || e.cat === cat)
}

/** Prévia parada do Noto (128 px, PNG), mais leve que o WebP animado de 512 px. */
export const notoStill = (cp: string) => notoUrl(cp).replace(/512\.webp$/, '128.png')

/**
 * Versão parada de uma URL animada conhecida (Noto ou memegen), para a regra da #60:
 * anima só sob demanda. Desconhecida = null (mostra a própria imagem, com lazy loading).
 */
export function stillOf(url?: string): string | null {
  if (!url) return null
  const n = url.match(/^(https:\/\/fonts\.gstatic\.com\/s\/e\/notoemoji\/latest\/[0-9a-f_]+\/)512\.webp$/)
  if (n) return `${n[1]}128.png`
  const m = url.match(/^(https:\/\/api\.memegen\.link\/images\/[^?]+)\.webp(\?.*)?$/)
  if (m) return `${m[1]}.jpg${m[2] ?? ''}`
  return null
}

export const reducedMotion = () => typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches
