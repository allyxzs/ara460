# Changelog — ARA 460 Muralha

## 1.0.0 — 2026-12-14

- Nascimento do ARA 460, a muralha da família 4xx: auditor local de
  CORS e headers de segurança em Go (só biblioteca padrão), slogan
  “nenhuma brecha sem vigia”. Nunca faz requisição de rede: audita
  configs e respostas salvas que já estão no disco.
- Nota 0–100 por fonte, média simples no relatório, com 20 regras de
  desconto nomeadas (CORS curinga/credenciais/origem nula/reflexão,
  HSTS, CSP unsafe-inline/eval/curinga, XCTO, clickjacking,
  Referrer/Permissions-Policy, Vary, exposição de versão, cookies sem
  travas), cada uma com severidade, evidência e correção. Conceitos:
  Fortaleza, Guarnecida, Vigiada, Brecha aberta, Ruína.
- Parser de texto local: respostas salvas `.http`, `add_header` do
  nginx, `Header set` do Apache, pares JSON/JS, `Set(...)`/
  `setHeader(...)` e idiomas de CORS em código (`origin: '*'`,
  `allow_origins=[...]`, `credentials: true`), incluindo reflexão de
  origem. Scan somente leitura (até 200 arquivos de 512 KiB), ignora
  `.env`, `.git`, `node_modules`, `vendor`, `dist` e `build`.
- Demo embutida determinística (`castelo-exemplo`):
  `resposta-salva.http` **20/100 Ruína** (11 achados, 1 crítico) ·
  `nginx.conf` **100/100 Fortaleza** · `cors.json` **78/100
  Guarnecida** (5 achados) → média **66,0/100 Vigiada**, 16 achados.
  As mesmas fontes em `exemplos/` reproduzem a demo via scan.
- CLI `demo`/`scan <pasta|arquivo>`/`serve`/`grafico`/`help` com
  `--json`; API JSON com 200/400/404/405 em `127.0.0.1:4600`
  (`/api/demo`, `/api/auditar`, `/api/scan`, `/api/saude`).
- Interface de muralha medieval: torres de pedra com ameias e janelas
  acesas, estandartes com a nota de cada fonte, tochas tremulando,
  portão de madeira com grade, escudo da média e pergaminho da vigia
  com brechas, correções e auditoria de texto colado/pasta local.
  Fontes do sistema, sem CDN.
- 12 testes (âncoras da demo, regras, parser, scan, API, gráfico byte
  a byte), CI em ubuntu-24.04 com setup-go, assets 820×460 em PIL e
  gráfico SVG gerado pelo código.
