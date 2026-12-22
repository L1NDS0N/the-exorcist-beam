package games

import (
	"slices"
	"strings"
)

// Baralho embutido da Megasenha: palavras comuns do pt-BR, por tema e
// dificuldade (facil | medio | dificil).
type theme struct {
	ID, Name string
	Words    [3]string // uma lista por dificuldade, separada por virgula
}

var deck = []theme{
	{"animais", "Animais", [3]string{
		"cachorro,gato,cavalo,vaca,porco,galinha,peixe,pato,leão,macaco,elefante,coelho,cobra,sapo,abelha,formiga,borboleta,tubarão",
		"girafa,jacaré,golfinho,coruja,morcego,tartaruga,pinguim,camelo,aranha,polvo,papagaio,canguru,esquilo,raposa,baleia",
		"tamanduá,ornitorrinco,camaleão,escorpião,capivara,porco-espinho,bicho-preguiça,avestruz,lagosta,vaga-lume"}},
	{"comida", "Comida e bebida", [3]string{
		"arroz,feijão,pizza,bolo,sorvete,chocolate,pão,queijo,ovo,banana,laranja,café,leite,batata,macarrão,pipoca,água,suco",
		"churrasco,feijoada,brigadeiro,coxinha,tapioca,pamonha,salada,sopa,mel,abacaxi,melancia,cebola,linguiça,rapadura,pastel",
		"canela,vinagre,alho-poró,gengibre,rabanada,fermento,berinjela,azeitona,marmelada,caldo de cana"}},
	{"casa", "Casa", [3]string{
		"cama,mesa,cadeira,porta,janela,sofá,fogão,geladeira,televisão,chuveiro,espelho,tapete,vassoura,travesseiro,escada,telhado,chave",
		"cortina,liquidificador,ventilador,panela,abajur,cobertor,torneira,varal,gaveta,relógio,tomada,lixeira,campainha,ferro de passar",
		"saca-rolhas,dobradiça,maçaneta,ralo,despensa,rodapé,extintor,cristaleira,penteadeira,interfone"}},
	{"lugares", "Lugares", [3]string{
		"praia,escola,hospital,igreja,mercado,cinema,parque,fazenda,cidade,floresta,montanha,restaurante,banco,aeroporto,padaria,piscina",
		"museu,farmácia,biblioteca,estádio,zoológico,cemitério,deserto,ilha,castelo,cachoeira,rodoviária,circo,caverna,ponte,feira",
		"farol,cartório,vulcão,pântano,labirinto,observatório,mosteiro,porão,garimpo,encruzilhada"}},
	{"profissoes", "Profissões", [3]string{
		"médico,professor,policial,bombeiro,dentista,motorista,cantor,cozinheiro,pintor,jogador,palhaço,garçom,padeiro",
		"advogado,engenheiro,carteiro,jornalista,mecânico,costureira,pescador,astronauta,detetive,fotógrafo,juiz,eletricista,veterinário",
		"arqueólogo,maestro,ourives,relojoeiro,dublador,equilibrista,sapateiro,taxidermista,alfaiate,apicultor"}},
	{"coisas", "Coisas", [3]string{
		"carro,bola,livro,celular,sapato,óculos,bicicleta,avião,barco,chapéu,guarda-chuva,mochila,lápis,tesoura,boneca,dinheiro,vela,câmera",
		"martelo,microfone,violão,binóculo,mala,âncora,bússola,paraquedas,termômetro,skate,lanterna,foguete,ímã,coroa,cofre,apito",
		"ampulheta,marca-passo,bumerangue,catapulta,pergaminho,periscópio,amuleto,sanfona,estetoscópio,quebra-cabeça"}},
	{"natureza", "Natureza e corpo", [3]string{
		"sol,lua,chuva,vento,mar,rio,fogo,neve,flor,árvore,pedra,estrela,nuvem,mão,olho,nariz,dente,cabelo",
		"trovão,arco-íris,terremoto,onda,semente,raiz,sombra,coração,joelho,cérebro,umbigo,sobrancelha,cotovelo,orvalho,espinho",
		"eclipse,avalanche,cometa,musgo,estalactite,cicatriz,impressão digital,maré,neblina,oásis"}},
	{"festa", "Festa e sentimentos", [3]string{
		"aniversário,natal,carnaval,presente,música,dança,beijo,abraço,medo,sono,fome,alegria,amigo,casamento,férias",
		"saudade,ciúme,segredo,surpresa,promessa,vergonha,coragem,preguiça,sorte,mentira,fantasia,fogueira,quadrilha,susto,fofoca",
		"nostalgia,destino,paciência,superstição,pesadelo,arrependimento,gratidão,déjà-vu,simpatia,ironia"}},
}

// card: a palavra (ou linha do quiz), o baralho de onde veio, variantes que valem
// como a mesma resposta e a dificuldade (1 a 3; 0 = sem nivel).
type card struct {
	Word, Theme string
	Alt         []string
	Level       int
}

// webCard: carta que o navegador do anfitriao sorteou do repertorio estatico
// (data/decks, #90) e mandou nas opcoes do jogo. O segredo so vai ao agente.
type webCard struct {
	Word  string   `json:"word"`
	Theme string   `json:"theme"`
	Alt   []string `json:"alt,omitempty"`
	Level int      `json:"d,omitempty"`
	Hint  string   `json:"hint,omitempty"`
	Emoji string   `json:"emoji,omitempty"`
}

// maxWebCards limita o que o navegador pode mandar.
const maxWebCards = 800

// webPool limpa as cartas vindas do navegador: corta tamanhos, tira repetidas e
// variantes de outra carta. Menos de 5 = usar o baralho embutido.
func webPool(in []webCard, limit int) []card {
	var out []card
	seen := map[string]bool{}
	for _, c := range in[:min(len(in), maxWebCards)] {
		x := card{Word: tidy(c.Word, limit), Theme: tidy(c.Theme, 30), Level: min(max(c.Level, 0), 3)}
		for _, a := range c.Alt[:min(len(c.Alt), 8)] {
			if a = tidy(a, limit); a != "" {
				x.Alt = append(x.Alt, a)
			}
		}
		keys := cardKeys(x)
		if len(keys[0]) < 2 || slices.ContainsFunc(keys, func(k string) bool { return seen[k] }) {
			continue
		}
		for _, k := range keys {
			seen[k] = true
		}
		out = append(out, x)
	}
	if len(out) < 5 {
		return nil
	}
	return out
}

var levels = map[string]int{"facil": 0, "medio": 1, "dificil": 2}

// cards devolve as palavras do tema e da dificuldade ("" = todos).
func cards(themeID, level string) []card {
	var out []card
	for _, t := range deck {
		if themeID != "" && themeID != t.ID {
			continue
		}
		for i, list := range t.Words {
			if n, ok := levels[level]; ok && n != i {
				continue
			}
			for w := range strings.SplitSeq(list, ",") {
				out = append(out, card{Word: w, Theme: t.Name, Level: i + 1})
			}
		}
	}
	return out
}
