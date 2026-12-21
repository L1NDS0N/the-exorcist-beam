# Estudo: certificado HTTPS confiável para o painel do HY300

Spike de 2026-12-21. Objetivo: tirar o aviso do autoassinado para liberar service worker/PWA/Web Push (#29), FedCM/login Google (#20) e `getUserMedia` (#22), **sem servidor nosso** e sem custo recorrente.

> Metodologia: documentação oficial lida em 2026-12-21 (links no fim) e medição real de tamanho de binário ARMv7. **Não foi emitido nenhum certificado de verdade**: isso exige conta/token do usuário, e este estudo não cria contas. O que não foi testado está marcado como *(não testado)*.

## TL;DR

- **Recomendado: Let's Encrypt via DNS-01 + subdomínio gratuito `nome.dedyn.io` (deSEC).** O nome resolve para o IP da LAN (192.168.x.x); o certificado é válido porque a prova é por TXT no DNS, não por acesso ao servidor.
- O usuário faz **uma vez**: criar conta deSEC, criar o nome e colar um token na aba Config. O agente cuida de A/TXT, emissão, renovação e fallback.
- Fallback sempre ativo: o mesmo `:8300` serve o autoassinado quando o acesso é por IP (SNI), então nada quebra se o DNS bloquear (rebinding) ou a internet cair.
- **sslip.io/nip.io não servem** (sem API de TXT, cota compartilhada). DuckDNS serve como plano B.
- CA local é a alternativa 100% offline, mas **não destrava FedCM/Google** (origem por IP é recusada pelo Google) e exige instalar a CA em cada aparelho.
- Também serve LE com DNS-01 num domínio próprio (~US$ 10/ano) + Cloudflare, se quiser independência de terceiros.

## 1. DNS-01 para nome que aponta a IP privado

DNS-01 só valida o TXT `_acme-challenge.<nome>`; o registro A pode apontar para 192.168.x.x sem problema. A CA nunca conecta no projetor. (HTTP-01/TLS-ALPN-01 são impossíveis: a CA não alcança IP privado. Os certificados de IP do Let's Encrypt também exigem IP público.)

| Opção | Emite? | API de TXT | Conta/token | Custo | Veredito |
|---|---|---|---|---|---|
| **deSEC** (`*.dedyn.io`) | Sim | API REST completa de RRsets (TXT/A) + endpoint dynDNS (`update.dedyn.io`) | Conta (e-mail) + token | Grátis (ONG) | **Melhor** |
| **DuckDNS** (`*.duckdns.org`) | Sim | `GET /update?domains=&token=&txt=` (+`clear=true`) | Conta (login social) + token | Grátis | Plano B. Um único TXT por domínio; documentado que o TXT vale também para sub-subdomínios. Há relato de que `clear=true` sem `txt=` vazio zera o IP em vez do TXT (cert-manager-duckdns-webhook#38): sempre enviar `txt=` junto *(não testado)* |
| **sslip.io / nip.io** | **Não** na prática | Nenhuma. Só dá TXT/NS por flag de configuração **do operador** do servidor DNS (README do sslip.io) | n/a | Grátis | **Inviável**: o usuário não controla nenhum registro |
| Domínio próprio + Cloudflare | Sim | API Cloudflare, token escopo `Zone.DNS:Edit` | Conta + token | ~US$ 10/ano | Mais robusto, mas tem custo recorrente |

**Rate limits**: o limite de 50 certs/semana é por *registered domain*, calculado pela Public Suffix List (PSL). Conferido na PSL de hoje: `dedyn.io` e `duckdns.org` **estão na PSL**, então cada `usuario.dedyn.io` / `usuario.duckdns.org` é seu próprio registered domain e a cota **não é compartilhada** entre usuários. `sslip.io` e `nip.io` **não estão** na PSL: todo mundo dividiria uma cota só (e mesmo assim não dá para emitir).

## 2. Limites e CAs alternativas

Let's Encrypt (doc de rate limits, hoje):
- 50 certificados/semana por registered domain (IPv4 conta como o próprio IP); **5/semana para o mesmo conjunto exato de nomes**; 300 pedidos/conta/3 h. Sem override para o limite de conjunto exato.
- **Renovação via ARI (ACME Renewal Information) é isenta de todos os limites.** Cliente deve usar ARI.
- Perfis: `classic` 90 dias, `tlsserver` 45 dias, `shortlived` ~6 dias. Recomendo `classic` (menos renovações num aparelho que fica desligado por longos períodos).
- Para 1 projetor por nome, estamos longe de qualquer limite. O risco real é *bug de loop de emissão*: o agente deve ter backoff e **nunca** reemitir sem necessidade (5/semana).

ZeroSSL e Google Trust Services (ACME): ambos exigem EAB (credencial de uma conta no próprio provedor; no GTS, conta Google Cloud). Pesam mais para o leigo, sem benefício aqui. **Só como plano de contingência**, não fazem parte do fluxo. *(Detalhes de EAB vêm de conhecimento prévio, não conferidos hoje.)*

## 3. Cliente ACME em Go no agente

Medição real (linux/arm GOARM=7, `CGO_ENABLED=0 -ldflags="-s -w"`, Go 1.27.5; programas mínimos, não o agente):

| Programa | Tamanho |
|---|---|
| base: `net/http` + `crypto/tls` + `ecdsa` | 4,0 MB |
| + `golang.org/x/crypto/acme` (Discover) | 6,75 MB |
| + `lego/v4` v4.35.2 com providers `duckdns` + `desec` | 5,77 MB |

Surpreendeu: o lego com dois providers ficou **menor** que o `x/crypto/acme` neste teste (ordem de grandeza: +1,8 a +2,7 MB sobre a base, e o agente já carrega parte disso). O tamanho **não decide**. *(Não medi o agente real porque `remote/agent` neste branch não tem `main` compilável; o delta sobre o binário real será menor, pois já inclui net/http/tls.)*

| | `x/crypto/acme` | `go-acme/lego` |
|---|---|---|
| Provedores DNS | Não tem; escrevemos 2 chamadas HTTP (~40 linhas cada) | Prontos (`desec`, `duckdns`, `cloudflare`, +100) |
| Espera de propagação / checagem no autoritativo | Escrever | Pronto |
| ARI, perfis (`classic`...), EAB | Parcial/manual | Suporte nativo |
| Dependências | Quase nenhuma | Árvore maior (go-jose, miekg/dns, nrdcg/desec...) |

**Recomendação: lego**, importando apenas os providers `desec` e `duckdns` (cada provider só entra no binário se importado), pelo ARI pronto e menos código nosso a manter. Se o peso da árvore de dependências incomodar, `x/crypto/acme` + 2 chamadas HTTP é o plano B viável.

Renovação (respeitando "nada em segundo plano"): **sem laço periódico**. O agente checa a validade (a) ao iniciar e (b) quando o painel é aberto/`/api/cert/status` consultado; se faltar < ~30 dias (ou ARI sinalizar), renova (~dezenas de segundos, memória transitória). Se o projetor ficou meses desligado e o cert venceu, o fallback autoassinado entra sozinho e a renovação roda na próxima subida. Recarregar via `tls.Config.GetCertificate` (sem reiniciar).

Armazenamento: mesma pasta de dados do agente (uid shell), arquivos `0600`: chave da conta ACME (ECDSA P-256), chave+cadeia do domínio, e o token DNS num arquivo **separado** que nunca é devolvido pela API nem entra em backup/export de settings. O token fica só no aparelho do usuário.

## 4. DNS rebinding (roteador/ISP descarta resposta com IP privado)

Quem faz isso: dnsmasq `stop-dns-rebind` (OpenWrt vem ligado por padrão), Pi-hole/AdGuard, FritzBox, pfSense/Unbound `private-address`, alguns DNS de operadora e DNS "seguros". O nome resolve para vazio/NXDOMAIN. *(Lista conhecida de uso comum, não testada em roteadores reais.)*

Detecção e fallback propostos:
1. O usuário continua abrindo pelo IP (`https://192.168.1.35:8300`, autoassinado). Nessa página, o painel **testa** o nome seguro: `fetch('https://nome.dedyn.io:8300/api/ping', {mode:'no-cors'})` com timeout curto (o agente libera CORS só para esse origin). Funcionou → banner "Abrir versão segura (PWA, notificações, login Google)" com link. Falhou → permanece no IP e mostra dica.
2. Detecção no lado do agente (aba Config): compara `net.LookupHost(nome)` do resolvedor do sistema com consulta DoH (1.1.1.1/8.8.8.8). Resposta só no DoH = rede bloqueia rebinding; mostra a correção.
3. Correções para o leigo/técnico: liberar o domínio no roteador (`rebind-domain-ok=/nome.dedyn.io/` no dnsmasq; "Domínio permitido" em Pi-hole/FritzBox), ou usar **DNS privado do Android** (Configurações > Rede > DNS privado = `dns.google` ou `one.one.one.one`), que ignora o DNS do roteador. DoH no navegador também contorna.
4. Como o certificado é escolhido por SNI no mesmo `:8300`, o acesso por IP **nunca deixa de funcionar** (autoassinado).

## 5. IP muda por DHCP

O certificado é do **nome**, não do IP: mudar de IP não exige reemissão. Só o A precisa mudar.
- O agente atualiza o A (deSEC: `PATCH` do RRset ou `update.dedyn.io?hostname=...&myipv4=<ip>`; DuckDNS: `&ip=`) **ao iniciar e quando detecta IP diferente do último enviado** (no start e a cada abertura do painel; sem laço de fundo). Usa `tlsx.LocalIPs()`.
- Recomendar **reserva DHCP** no roteador (o IP já é fixo na prática: 192.168.1.35).
- Se o A ficar desatualizado, o nome aponta para outro aparelho; o acesso por IP segue funcionando e o painel avisa. TTL baixo ajuda: DuckDNS aceita ~60 s; para deSEC o TTL mínimo de contas gratuitas pode ser maior (~3600 s) *(conferir)*.
- Wildcard (`*.nome.dedyn.io`) é desnecessário: um nome só.

## 6. Google OAuth / FedCM (#20)

Regras do Console (ajuda do Google Cloud, "Manage OAuth Clients"): *Authorized JavaScript origins* devem ser **HTTPS** (exceto localhost), **sem IP cru** (exceto localhost), sem curinga/caminho/query, e o TLD precisa estar na PSL. Consequências:
- `https://192.168.1.35:8300` **não é aceito** → hoje não há login Google possível, nem com CA local. O nome é pré-requisito.
- `https://nome.dedyn.io:8300`: HTTPS, hostname, TLD `io` na PSL, porta é permitida em origem → **deve ser aceito**. *(Não testado: exige criar o Client ID no projeto Google do usuário.)* O doc não diz nada específico sobre IP privado por trás do nome; o Google valida a string da origem, não o IP resolvido.
- Atenção: na tela de consentimento, "Authorized domains" não aceita sufixo público (`dedyn.io`). Em modo "Testing" ou uso pessoal não atrapalha; publicar/verificar o app para terceiros exigiria domínio próprio.
- Cada dono de projetor cria o próprio Client ID e cadastra a sua origem (até 100 origens por cliente).

## 7. Alternativa: CA local gerada pelo agente

O agente gera uma CA (com **Name Constraints** limitando a IPs privados/nome do projetor, para reduzir o estrago se vazar) e emite o certificado do servidor com SAN do IP. O usuário instala a CA em cada aparelho:

- **Android 11**: baixar `.crt` no painel; Configurações > Segurança > Criptografia e credenciais > Instalar um certificado > **Certificado de CA** (exige bloqueio de tela; mostra aviso de "rede pode ser monitorada"). Chrome do Android confia em CA de usuário, então service worker, push e getUserMedia funcionam como em cert público. *(Comportamento do Chrome conhecido, não testado em aparelho.)* Firefox Android exige habilitar CAs de terceiros em configurações escondidas. Apps nativos Android 7+ ignoram CA de usuário por padrão (irrelevante para o navegador).
- **iOS**: abrir o `.mobileconfig/.cer` no Safari, instalar o perfil (Ajustes), depois Ajustes > Geral > Sobre > **Ajustes de Confiança de Certificado** > ativar confiança total.
- **Windows/Chrome**: duplo clique no `.crt` > Instalar > "Autoridades de Certificação Raiz Confiáveis" (Chrome usa o repositório do SO; Firefox tem repositório próprio ou `enterprise_roots`).
- Prós: 100% offline, funciona pelo IP, sem conta nem DNS, sem rebinding. Contras: instalar em **cada** aparelho (fricção alta para leigo), CA no aparelho do usuário é risco, e **não resolve #20** (origem por IP é recusada pelo Google).

## 8. Recomendação final

**Fluxo do usuário (uma vez, ~3 min):**
1. Criar conta grátis em desec.io (e-mail + captcha).
2. Criar o nome `meuprojetor.dedyn.io` (dashboard) e um token em *Token management*.
3. No painel (por IP, como hoje) > Config > "Certificado confiável": colar nome e token > "Ativar".
4. O agente grava o A (IP da LAN), emite o certificado (staging primeiro para validar, depois produção) e mostra "Pronto. Abra https://meuprojetor.dedyn.io:8300". Se o roteador bloquear, aparece a dica da seção 4.

**Esboço de implementação (nada disso foi feito; fluxo atual intocado):**
- `internal/acmex`: conta/chave, pedido DNS-01 via lego (providers `desec`/`duckdns`), ARI, backoff (nunca > 1 pedido/dia sem sucesso), `Status()`.
- `internal/ddns`: sincroniza o A com `tlsx.LocalIPs()` (start + abertura do painel, só se mudou).
- `tlsx`: `GetCertificate` por SNI (nome → LE se válido; IP/outros/expirado → autoassinado). Mesma porta única.
- `settings`: `cert.domain`, `cert.provider`, `cert.staging`; token em arquivo próprio `0600`.
- Flags: `-acme-dir`, `-acme-staging` (para testes).
- API: `GET /api/cert/status`, `POST /api/cert/setup`, `POST /api/cert/renew`, `GET /api/ping` (com CORS restrito, para a sonda de rebinding).
- UI em Config: cartão com estado (expira em X dias, A = IP atual), botões Ativar/Renovar/Remover, aviso de rebinding e link "versão segura" no banner.
- Testes: unitários com Pebble (servidor ACME de teste) + provider DNS fake; sem rede em CI.

**Riscos:** dependência de deSEC/DuckDNS (se o DNS cair, cai para IP); token DNS no aparelho; rebinding em redes específicas; limite 5/semana (mitigado por backoff). **Plano B** de provedor: DuckDNS; **plano C**: domínio próprio + Cloudflare; **plano D**: CA local (só PWA/push/mic, sem Google).

## Fontes

- Rate limits Let's Encrypt: https://letsencrypt.org/docs/rate-limits/ · Perfis: https://letsencrypt.org/docs/profiles/
- Public Suffix List (dedyn.io, duckdns.org presentes; sslip.io/nip.io ausentes): https://raw.githubusercontent.com/publicsuffix/list/main/public_suffix_list.dat
- DuckDNS spec (TXT API): https://www.duckdns.org/spec.jsp · bug `clear`: https://github.com/alextio/cert-manager-duckdns-webhook/issues/38
- deSEC: https://desec.readthedocs.io/en/latest/dyndns/update-api.html · limites https://desec.readthedocs.io/en/latest/rate-limits.html
- sslip.io README: https://github.com/cunnie/sslip.io
- Google, regras de origens JS: https://support.google.com/cloud/answer/15549257 · https://developers.google.com/identity/protocols/oauth2/javascript-implicit-flow
- lego: https://github.com/go-acme/lego
