// Demo embutida e determinística: três fontes fictícias fixas que
// passam pelo mesmo parser/auditor do scan real. Os mesmos números
// em qualquer máquina, em qualquer data — âncoras dos testes/gráfico.
//
//	resposta-salva.http  20/100 Ruína      (11 achados, 1 crítico)
//	nginx.conf          100/100 Fortaleza  (0 achados)
//	cors.json            78/100 Guarnecida (5 achados)
//	média                66,0/100 Vigiada  (16 achados no total)
package main

const demoResposta = `HTTP/1.1 200 OK
Server: nginx/1.25.3
X-Powered-By: Express
Access-Control-Allow-Origin: *
Access-Control-Allow-Credentials: true
Access-Control-Allow-Headers: *
Content-Type: application/json
`

const demoNginx = `server {
    listen 443 ssl;
    server_name app.exemplo.com.br;
    add_header Access-Control-Allow-Origin "https://app.exemplo.com.br" always;
    add_header Access-Control-Allow-Credentials "true" always;
    add_header Vary "Origin" always;
    add_header Strict-Transport-Security "max-age=63072000; includeSubDomains; preload" always;
    add_header Content-Security-Policy "default-src 'self'; frame-ancestors 'none'" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-Frame-Options "DENY" always;
    add_header Referrer-Policy "strict-origin-when-cross-origin" always;
    add_header Permissions-Policy "camera=(), microphone=(), geolocation=()" always;
}
`

const demoJSON = `{
  "Access-Control-Allow-Origin": "https://parceiro.exemplo.com",
  "Strict-Transport-Security": "max-age=86400",
  "Content-Security-Policy": "default-src 'self'; script-src 'self' 'unsafe-inline'",
  "X-Content-Type-Options": "nosniff",
  "X-Frame-Options": "SAMEORIGIN",
  "Referrer-Policy": "no-referrer"
}
`

// RelatorioDemo audita as três fontes embutidas.
func RelatorioDemo() Relatorio {
	fontes := []Fonte{
		Auditar("resposta-salva.http", demoResposta),
		Auditar("nginx.conf", demoNginx),
		Auditar("cors.json", demoJSON),
	}
	return Consolidar("castelo-exemplo", "demo embutida (3 fontes fictícias, sem rede)", fontes)
}
