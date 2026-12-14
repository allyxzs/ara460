<div align="center">
  <img src="assets/logo.svg" width="820" alt="ARA 460 — Muralha">
  <p><strong>🏰 Nenhuma brecha sem vigia.</strong></p>
  <p>Auditor local de <strong>CORS e headers de segurança</strong> em Go (só biblioteca
  padrão): lê configs e respostas HTTP salvas que já estão no seu disco —
  nginx, Apache, JSON, código, arquivos <code>.http</code> — e aponta cada brecha
  com evidência e correção. <strong>Nunca faz requisição de rede</strong>: nem para
  “conferir” um site.</p>
  <p>
    <img alt="Go 1.22" src="https://img.shields.io/badge/Go-1.22-00ADD8">
    <img alt="Testes" src="https://img.shields.io/badge/testes-12%2F12-brightgreen">
    <img alt="Porta" src="https://img.shields.io/badge/web-127.0.0.1%3A4600-31427e">
    <img alt="Licença MIT" src="https://img.shields.io/badge/licen%C3%A7a-MIT-blue">
  </p>
  <img src="assets/demo.gif" width="820" alt="Demo do ARA 460 Muralha: os estandartes das três fontes da demo se desenrolam na muralha de pedra entre as torres com ameias — vermelho 20 para a resposta salva, verde 100 para o nginx.conf e âmbar 78 para o cors.json — enquanto o escudo sobre o portão com grade conta até a média 66,0 e as tochas tremulam">
</div>

## O que é

O **Muralha** é o ARA 460 da família 4xx (ferramentas de dev locais e
privadas). Ele responde, com uma muralha medieval: **os headers que o
meu serviço entrega têm brecha — e qual pedra reforçar primeiro?**

Diferente de scanners online (que exigem expor a URL e mandam o alvo
para terceiros), aqui a auditoria é sobre **texto local**: a config que
você vai subir, a resposta que você salvou com `curl -i > resposta.http`
ontem, o trecho de código com `cors(...)`. Código e config privados
continuam privados — não há cliente HTTP de saída neste programa.

A interface é uma **muralha de pedra ao entardecer**: duas **torres com
ameias** e janelas acesas, **estandartes** pendurados com a nota de cada
fonte (vermelho, âmbar ou verde), **tochas** tremulando ao lado do
**portão de madeira com grade**, e o **escudo azul** sobre o portão com
a nota média. Ao lado, o **pergaminho da vigia** lista cada brecha com
severidade, desconto, evidência e correção — e aceita colar uma
resposta salva ou apontar uma pasta local para auditar na hora.

## A nota, explicada

Cada fonte começa em **100** e perde pontos por brecha nomeada (piso 0).
A nota do relatório é a **média simples** das fontes. Nenhum desconto é
caixa-preta: todos aparecem com evidência e correção.

| Regra | Severidade | Desconto | O que é observado |
| --- | --- | ---: | --- |
| `cors-reflete-origem` | alta | −22 | `Access-Control-Allow-Origin` ecoa a origem do pedido (`req.headers.origin`, `$http_origin`…) |
| `cors-curinga-com-credenciais` | **crítica** | −18 | curinga `*` combinado com `Allow-Credentials: true` |
| `cors-origem-nula` | alta | −18 | `Access-Control-Allow-Origin: null` |
| `cors-curinga` | alta | −12 | `Access-Control-Allow-Origin: *` |
| `cors-headers-curinga-com-credenciais` | alta | −8 | `Allow-Headers: *` com credenciais ligadas |
| `sem-csp` | alta | −8 | sem `Content-Security-Policy` |
| `csp-unsafe-eval` | alta | −8 | CSP com `'unsafe-eval'` |
| `sem-hsts` | média | −8 | sem `Strict-Transport-Security` |
| `csp-unsafe-inline` | média | −8 | CSP com `'unsafe-inline'` |
| `csp-curinga` | média | −8 | curinga em `default-src`/`script-src` do CSP |
| `sem-xcto` | média | −6 | sem `X-Content-Type-Options: nosniff` |
| `sem-protecao-frame` | média | −6 | nem `X-Frame-Options` nem `frame-ancestors` |
| `cookie-sem-travas` | média | −6 | `Set-Cookie` sem HttpOnly/Secure/SameSite completos |
| `sem-referrer-policy` | baixa | −4 | sem `Referrer-Policy` |
| `sem-permissions-policy` | baixa | −4 | sem `Permissions-Policy` |
| `sem-vary-origin` | baixa | −4 | CORS específico sem `Vary: Origin` |
| `hsts-curto` | baixa | −4 | HSTS com `max-age` < 1 ano |
| `exposicao-server` | baixa | −3 | `Server` expõe versão |
| `exposicao-powered-by` | baixa | −3 | `X-Powered-By` expõe a stack |
| `hsts-sem-subdominios` | baixa | −2 | HSTS sem `includeSubDomains` |

Sem CORS nenhum **não** é brecha (navegadores de outras origens
simplesmente não leem a resposta) e vira um acerto registrado, assim
como cada header correto encontrado.

Faixas do conceito: **Fortaleza** ≥ 90 · **Guarnecida** ≥ 75 ·
**Vigiada** ≥ 50 · **Brecha aberta** ≥ 25 · **Ruína** < 25. O veredito
sempre nomeia a fonte de menor nota como primeiro reforço.

## Valores reais da demo

A demo é um **castelo-exemplo embutido e determinístico**: três fontes
fictícias fixas que passam pelo mesmo parser e auditor do scan real.
Os mesmos números em qualquer máquina, em qualquer data — são as
âncoras conferidas pelos testes e pelo gráfico. As mesmas três fontes
estão em [`exemplos/`](exemplos/), então `./bin/ara460 scan exemplos`
reproduz a demo a partir do disco:

| Fonte | Nota | Achados | Leitura |
| --- | ---: | ---: | --- |
| `resposta-salva.http` | **20/100 — Ruína** | 11 (1 crítico) | curinga `*` + credenciais + `Allow-Headers: *`, sem CSP/HSTS/XCTO/frame/referrer/permissions, `Server` e `X-Powered-By` expostos (−80) |
| `nginx.conf` | **100/100 — Fortaleza** | 0 | origem nomeada + `Vary: Origin`, HSTS longo com subdomínios, CSP `default-src 'self'`, e todos os headers clássicos |
| `cors.json` | **78/100 — Guarnecida** | 5 | CSP com `'unsafe-inline'` (−8), HSTS curto sem subdomínios (−6), sem `Permissions-Policy` (−4), sem `Vary: Origin` (−4) |
| **Média** | **66,0/100 — Vigiada** | **16** (1 crítico, 3 altos, 4 médios, 8 baixos) | “Reforce primeiro resposta-salva.http (20/100 — Ruína): é a pedra mais solta da muralha.” |

![Print da muralha da demo](assets/print.png)

![Gráfico gerado da demo](assets/grafico.svg)

## Como rodar

Requer **Go 1.22+**. Nada para instalar além disso (zero dependências:
só a biblioteca padrão).

```sh
./bin/ara460 demo                 # castelo-exemplo embutido
./bin/ara460 demo --json          # o mesmo, em JSON
./bin/ara460 scan exemplos        # audita configs/respostas de uma pasta
./bin/ara460 scan resposta.http   # …ou um arquivo só
./bin/ara460 serve                # muralha web em http://127.0.0.1:4600
./bin/ara460 grafico              # regenera assets/grafico.svg
./bin/ara460 help
```

O `scan` percorre a pasta (somente leitura) e audita arquivos
`.conf`, `.http`, `.txt`, `.json`, `.yaml`, `.toml`, `.js`, `.ts`,
`.go`, `.py` e nomes conhecidos (`nginx.conf`, `.htaccess`, `_headers`)
que contenham headers reconhecidos — até 200 arquivos de 512 KiB.
Pastas `.git`, `node_modules`, `vendor`, `dist` e `build` são puladas,
e arquivos `.env` **nunca são lidos**.

Formatos entendidos pelo parser: linhas de resposta salva
(`Nome: valor`), `add_header` do nginx, `Header set` do Apache, pares
JSON/JS (`"Nome": "valor"`), chamadas `Set("Nome", "valor")` /
`setHeader(...)`, e idiomas de CORS em código (`origin: '*'`,
`allow_origins=[...]`, `credentials: true`, `AllowCredentials: true`),
incluindo a reflexão de origem.

## API local

Servindo **somente em `127.0.0.1:4600`**, sem CDN e sem fontes externas:

| Rota | Método | Resposta |
| --- | --- | --- |
| `/` | GET | a muralha (interface-objeto) |
| `/api/demo` | GET | relatório da demo em JSON |
| `/api/auditar` | POST `{"nome": "...", "conteudo": "..."}` | audita texto colado |
| `/api/scan` | GET `?path=<pasta>` ou POST `{"path": "<pasta>"}` | audita pasta local |
| `/api/saude` | GET | `{"ok": true, "sem_rede": true, ...}` |

Erros são JSON com status honestos: **400** para JSON inválido, texto
vazio ou caminho sem fontes; **404** para rota desconhecida; **405**
para método errado (com header `Allow`).

## Privacidade

- **100% local**: lê apenas os arquivos que você indica (ou o texto que
  você cola). Não há telemetria, conta, nuvem nem requisição de saída —
  o programa nem contém um cliente HTTP.
- O servidor web escuta **só em `127.0.0.1`**; nada fica exposto na rede.
- Arquivos `.env` são ignorados por desenho; o scan é somente leitura e
  não escreve na pasta auditada.

## Limitações honestas

- É uma auditoria de **texto**: ela julga o que está escrito na config
  ou na resposta salva. Se o servidor em produção entrega headers
  diferentes (proxy, CDN, middleware que sobrescreve), salve a resposta
  real (`curl -i`) e audite esse arquivo.
- O parser é heurístico e conservador: reconhece os formatos listados
  acima e ignora o resto. Configs geradas por templates muito indiretos
  podem escapar — cole o trecho final renderizado.
- As regras são um recorte opinativo e documentado (tabela acima), não
  uma certificação: CSP bem desenhado, por exemplo, merece revisão
  humana além de caçar `unsafe-*`.
- HSTS só faz sentido sobre HTTPS; numa config só-HTTP o desconto de
  `sem-hsts` é um lembrete, não um veredito.

## Estrutura

```
main.go          CLI demo/scan/serve/grafico/help (+ --json)
muralha.go       parser de headers + regras de auditoria + nota
demo.go          castelo-exemplo determinístico (20/100/78 → 66,0)
scan.go          varredura local somente leitura (ignora .env)
web.go           servidor 127.0.0.1:4600 e API JSON 200/400/404/405
pagina.go        a muralha medieval (HTML/CSS/JS embutidos, sem CDN)
grafico.go       gráfico SVG das torres, byte a byte reproduzível
muralha_test.go  12 testes (âncoras, regras, parser, scan, API, gráfico)
exemplos/        as três fontes da demo, para scan a partir do disco
tools/           gerador dos assets 820×460 em PIL
assets/          logo.svg · demo.gif · print.png · grafico.svg
```

## Testes

```sh
go vet ./...
go test ./... -count=1
./bin/ara460 grafico /tmp/g.svg && diff assets/grafico.svg /tmp/g.svg
```

12 testes cobrem as âncoras da demo (20/100/78, média 66,0, 16 achados),
cada família de regra (CORS, HSTS, CSP, clickjacking, cookies,
exposição), os formatos do parser (nginx, Apache, JSON, JS, Python, Go),
o scan em pasta real (incluindo ignorar `.env`), a API completa
(200/400/404/405) e o gráfico byte a byte. CI em `ubuntu-24.04` com
`setup-go`, demo, scan dos exemplos e diff do gráfico.

## Licença

MIT — veja [LICENSE](LICENSE).
