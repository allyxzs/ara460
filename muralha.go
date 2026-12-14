// ARA 460 Muralha — auditor local de CORS e headers de segurança.
//
// Slogan: "Nenhuma brecha sem vigia."
//
// O Muralha lê apenas texto que já está no disco: configs (nginx,
// Apache, JSON, código com headers/CORS) e respostas HTTP salvas
// (.http, .txt). Ele NUNCA faz requisição de rede: não há cliente
// HTTP de saída neste programa, só o servidor local em 127.0.0.1.
package main

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Achado é uma brecha (ou observação) encontrada numa fonte.
type Achado struct {
	Regra      string `json:"regra"`
	Severidade string `json:"severidade"` // critica | alta | media | baixa
	Desconto   int    `json:"desconto"`
	Titulo     string `json:"titulo"`
	Evidencia  string `json:"evidencia"`
	Correcao   string `json:"correcao"`
}

// Fonte é um arquivo/texto auditado: headers extraídos e nota.
type Fonte struct {
	Nome     string            `json:"nome"`
	Tipo     string            `json:"tipo"` // resposta-salva | nginx | apache | config | codigo | texto
	Headers  map[string]string `json:"headers"`
	Nota     int               `json:"nota"`
	Conceito string            `json:"conceito"`
	Achados  []Achado          `json:"achados"`
	Acertos  []string          `json:"acertos"`
}

// Relatorio agrega as fontes auditadas.
type Relatorio struct {
	Projeto  string  `json:"projeto"`
	Origem   string  `json:"origem"`
	Nota     float64 `json:"nota"`
	Conceito string  `json:"conceito"`
	Veredito string  `json:"veredito"`
	Fontes   []Fonte `json:"fontes"`
	Achados  int     `json:"achados"`
	Criticos int     `json:"criticos"`
	Altos    int     `json:"altos"`
	Medios   int     `json:"medios"`
	Baixos   int     `json:"baixos"`
	SemRede  bool    `json:"sem_rede"`
}

// Conceito traduz a nota na linguagem da muralha.
func Conceito(nota float64) string {
	switch {
	case nota >= 90:
		return "Fortaleza"
	case nota >= 75:
		return "Guarnecida"
	case nota >= 50:
		return "Vigiada"
	case nota >= 25:
		return "Brecha aberta"
	default:
		return "Ruína"
	}
}

// headersConhecidos: nomes canônicos que o parser reconhece.
var headersConhecidos = map[string]string{
	"access-control-allow-origin":      "Access-Control-Allow-Origin",
	"access-control-allow-credentials": "Access-Control-Allow-Credentials",
	"access-control-allow-headers":     "Access-Control-Allow-Headers",
	"access-control-allow-methods":     "Access-Control-Allow-Methods",
	"access-control-expose-headers":    "Access-Control-Expose-Headers",
	"access-control-max-age":           "Access-Control-Max-Age",
	"strict-transport-security":        "Strict-Transport-Security",
	"content-security-policy":          "Content-Security-Policy",
	"x-content-type-options":           "X-Content-Type-Options",
	"x-frame-options":                  "X-Frame-Options",
	"referrer-policy":                  "Referrer-Policy",
	"permissions-policy":               "Permissions-Policy",
	"cross-origin-opener-policy":       "Cross-Origin-Opener-Policy",
	"cross-origin-embedder-policy":     "Cross-Origin-Embedder-Policy",
	"cross-origin-resource-policy":     "Cross-Origin-Resource-Policy",
	"x-xss-protection":                 "X-XSS-Protection",
	"server":                           "Server",
	"x-powered-by":                     "X-Powered-By",
	"vary":                             "Vary",
	"content-type":                     "Content-Type",
	"cache-control":                    "Cache-Control",
	"set-cookie":                       "Set-Cookie",
}

var (
	reNginx  = regexp.MustCompile(`(?i)add_header\s+([A-Za-z][A-Za-z0-9-]*)\s+(?:"([^"]*)"|'([^']*)'|([^;\s]+))`)
	reApache = regexp.MustCompile(`(?i)^\s*Header\s+(?:always\s+)?(?:set|append|merge)\s+([A-Za-z][A-Za-z0-9-]*)\s+(?:"([^"]*)"|'([^']*)'|(\S+))`)
	reSet    = regexp.MustCompile(`(?i)(?:Set|Add|set_header|setHeader|header)\s*\(\s*["']([A-Za-z][A-Za-z0-9-]*)["']\s*,\s*(?:"([^"]*)"|'([^']*)')`)
	reKV     = regexp.MustCompile(`(?:"([A-Za-z][A-Za-z0-9-]*)"\s*[:=]\s*"([^"]*)"|'([A-Za-z][A-Za-z0-9-]*)'\s*[:=]\s*'([^']*)')`)
	reLinha  = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9-]*)\s*:\s*(.+?)\s*$`)
	reCred   = regexp.MustCompile(`(?i)(allow[_-]?credentials|AllowCredentials|credentials)\s*[:=]\s*(true|True|TRUE)`)
	reOrigem = regexp.MustCompile(`(?i)(allow[_-]?origins?|AllowedOrigins|allowedOrigins|origins?)\s*[:=]\s*(\[[^\]]*\]|"[^"]*"|'[^']*'|[\w.*:/-]+)`)
	reURL    = regexp.MustCompile(`https?://[A-Za-z0-9._~:/?#\[\]@!$&'()*+,;=%-]+`)
)

// ExtrairHeaders lê um texto local (config, código ou resposta salva)
// e devolve os headers reconhecidos, sem tocar a rede.
func ExtrairHeaders(texto string) map[string]string {
	headers := map[string]string{}
	guardar := func(nome, valor string) {
		canonico, ok := headersConhecidos[strings.ToLower(strings.TrimSpace(nome))]
		if !ok {
			return
		}
		valor = strings.TrimSpace(valor)
		// Remove aspas só se cercarem o valor inteiro (CSP usa 'self').
		if len(valor) >= 2 && (valor[0] == '"' || valor[0] == '\'') &&
			valor[len(valor)-1] == valor[0] {
			valor = strings.TrimSpace(valor[1 : len(valor)-1])
		}
		if valor != "" {
			headers[canonico] = valor
		}
	}
	for _, linha := range strings.Split(texto, "\n") {
		trim := strings.TrimSpace(linha)
		if strings.HasPrefix(trim, "#") || strings.HasPrefix(trim, "//") {
			continue
		}
		// Reflexão de origem: ACAO recebe a origem do pedido.
		baixo := strings.ToLower(linha)
		if strings.Contains(baixo, "access-control-allow-origin") &&
			(strings.Contains(baixo, "req.headers.origin") ||
				strings.Contains(baixo, "request.headers.origin") ||
				strings.Contains(baixo, "$http_origin")) {
			headers["Access-Control-Allow-Origin"] = "(reflete a origem do pedido)"
			continue
		}
		if m := reNginx.FindStringSubmatch(linha); m != nil {
			guardar(m[1], primeiroNaoVazio(m[2], m[3], m[4]))
			continue
		}
		if m := reApache.FindStringSubmatch(linha); m != nil {
			guardar(m[1], primeiroNaoVazio(m[2], m[3], m[4]))
			continue
		}
		if m := reSet.FindStringSubmatch(linha); m != nil {
			guardar(m[1], primeiroNaoVazio(m[2], m[3]))
			continue
		}
		for _, m := range reKV.FindAllStringSubmatch(linha, -1) {
			guardar(primeiroNaoVazio(m[1], m[3]), primeiroNaoVazio(m[2], m[4]))
		}
		if m := reLinha.FindStringSubmatch(trim); m != nil {
			guardar(m[1], m[2])
		}
	}
	// Idiomas de CORS em código/config viram headers equivalentes.
	if _, ok := headers["Access-Control-Allow-Origin"]; !ok {
		if m := reOrigem.FindStringSubmatch(texto); m != nil {
			valor := m[2]
			switch {
			case strings.Contains(valor, `"*"`) || strings.Contains(valor, `'*'`) ||
				strings.TrimSpace(valor) == "*":
				headers["Access-Control-Allow-Origin"] = "*"
			default:
				if url := reURL.FindString(valor); url != "" {
					headers["Access-Control-Allow-Origin"] = strings.TrimRight(url, `"',]`)
				}
			}
		}
	}
	if _, ok := headers["Access-Control-Allow-Credentials"]; !ok && reCred.MatchString(texto) {
		headers["Access-Control-Allow-Credentials"] = "true"
	}
	return headers
}

func primeiroNaoVazio(valores ...string) string {
	for _, v := range valores {
		if v != "" {
			return v
		}
	}
	return ""
}

// TipoFonte classifica a fonte pelo nome/conteúdo (só rótulo).
func TipoFonte(nome, texto string) string {
	baixo := strings.ToLower(nome)
	switch {
	case strings.HasSuffix(baixo, ".http") || strings.HasPrefix(strings.TrimSpace(texto), "HTTP/"):
		return "resposta-salva"
	case strings.Contains(baixo, "nginx") || strings.Contains(texto, "add_header"):
		return "nginx"
	case strings.Contains(baixo, "htaccess") || strings.Contains(baixo, "apache"):
		return "apache"
	case strings.HasSuffix(baixo, ".json") || strings.HasSuffix(baixo, ".yaml") ||
		strings.HasSuffix(baixo, ".yml") || strings.HasSuffix(baixo, ".toml"):
		return "config"
	case strings.HasSuffix(baixo, ".go") || strings.HasSuffix(baixo, ".js") ||
		strings.HasSuffix(baixo, ".ts") || strings.HasSuffix(baixo, ".py"):
		return "codigo"
	default:
		return "texto"
	}
}

// Auditar aplica as regras a uma fonte. Nota = 100 − descontos (piso 0).
// Cada desconto é nomeado e traz evidência + correção: nada é caixa-preta.
func Auditar(nome, texto string) Fonte {
	h := ExtrairHeaders(texto)
	f := Fonte{Nome: nome, Tipo: TipoFonte(nome, texto), Headers: h,
		Achados: []Achado{}, Acertos: []string{}}
	desconto := 0
	brecha := func(regra, sev string, pontos int, titulo, evidencia, correcao string) {
		f.Achados = append(f.Achados, Achado{regra, sev, pontos, titulo, evidencia, correcao})
		desconto += pontos
	}
	acao, temACAO := h["Access-Control-Allow-Origin"]
	cred := strings.EqualFold(h["Access-Control-Allow-Credentials"], "true")

	// --- CORS ---
	switch {
	case !temACAO:
		f.Acertos = append(f.Acertos, "sem Access-Control-Allow-Origin: navegadores de outras origens não leem a resposta")
	case acao == "*":
		brecha("cors-curinga", "alta", 12, "CORS aberto para qualquer origem (*)",
			"Access-Control-Allow-Origin: *",
			"liste as origens exatas permitidas em vez de *")
		if cred {
			brecha("cors-curinga-com-credenciais", "critica", 18,
				"Curinga * combinado com credenciais",
				"Access-Control-Allow-Credentials: true junto de *",
				"com credenciais, ecoe apenas origens de uma lista branca")
		}
	case strings.EqualFold(acao, "null"):
		brecha("cors-origem-nula", "alta", 18, "CORS aceita a origem \"null\"",
			"Access-Control-Allow-Origin: null",
			"nunca confie em null: iframes sandboxed e arquivos locais a enviam")
	case strings.Contains(acao, "reflete"):
		brecha("cors-reflete-origem", "alta", 22, "CORS reflete qualquer origem do pedido",
			"Access-Control-Allow-Origin recebe a origem enviada pelo cliente",
			"valide a origem contra uma lista branca antes de ecoá-la")
	default:
		f.Acertos = append(f.Acertos, "CORS restrito a origem nomeada: "+acao)
		if !strings.Contains(strings.ToLower(h["Vary"]), "origin") {
			brecha("sem-vary-origin", "baixa", 4, "Sem Vary: Origin com CORS específico",
				"resposta varia por origem, mas caches não sabem disso",
				"adicione Vary: Origin")
		} else {
			f.Acertos = append(f.Acertos, "Vary: Origin presente para caches")
		}
	}
	if cred && strings.TrimSpace(h["Access-Control-Allow-Headers"]) == "*" {
		brecha("cors-headers-curinga-com-credenciais", "alta", 8,
			"Allow-Headers curinga com credenciais",
			"Access-Control-Allow-Headers: * com credenciais ligadas",
			"liste os headers permitidos um a um")
	}

	// --- HSTS ---
	if hsts, ok := h["Strict-Transport-Security"]; !ok {
		brecha("sem-hsts", "media", 8, "Sem Strict-Transport-Security (HSTS)",
			"nenhum header HSTS na fonte",
			"Strict-Transport-Security: max-age=63072000; includeSubDomains; preload")
	} else {
		maxAge := -1
		if m := regexp.MustCompile(`max-age=(\d+)`).FindStringSubmatch(hsts); m != nil {
			maxAge, _ = strconv.Atoi(m[1])
		}
		if maxAge < 31536000 {
			brecha("hsts-curto", "baixa", 4, "HSTS com max-age curto",
				"Strict-Transport-Security: "+hsts,
				"use max-age de pelo menos 31536000 (1 ano)")
		}
		if !strings.Contains(strings.ToLower(hsts), "includesubdomains") {
			brecha("hsts-sem-subdominios", "baixa", 2, "HSTS sem includeSubDomains",
				"Strict-Transport-Security: "+hsts,
				"acrescente includeSubDomains após conferir os subdomínios")
		}
		if maxAge >= 31536000 && strings.Contains(strings.ToLower(hsts), "includesubdomains") {
			f.Acertos = append(f.Acertos, "HSTS longo com includeSubDomains")
		}
	}

	// --- CSP ---
	csp, temCSP := h["Content-Security-Policy"]
	if !temCSP {
		brecha("sem-csp", "alta", 8, "Sem Content-Security-Policy",
			"nenhum header CSP na fonte",
			"comece com Content-Security-Policy: default-src 'self'")
	} else {
		baixo := strings.ToLower(csp)
		if strings.Contains(baixo, "'unsafe-inline'") {
			brecha("csp-unsafe-inline", "media", 8, "CSP permite 'unsafe-inline'",
				"Content-Security-Policy: "+csp,
				"troque por nonces ou hashes nos scripts/estilos")
		}
		if strings.Contains(baixo, "'unsafe-eval'") {
			brecha("csp-unsafe-eval", "alta", 8, "CSP permite 'unsafe-eval'",
				"Content-Security-Policy: "+csp,
				"remova eval()/new Function ou isole o trecho")
		}
		if regexp.MustCompile(`(default-src|script-src)\s+[^;]*\*`).MatchString(baixo) {
			brecha("csp-curinga", "media", 8, "CSP com curinga em default-src/script-src",
				"Content-Security-Policy: "+csp,
				"liste as origens exatas de scripts")
		}
		if len(f.Achados) == 0 || !strings.Contains(baixo, "unsafe") {
			f.Acertos = append(f.Acertos, "CSP presente sem unsafe-inline/unsafe-eval")
		}
	}

	// --- Headers clássicos ---
	if v, ok := h["X-Content-Type-Options"]; !ok || !strings.EqualFold(v, "nosniff") {
		ev := "nenhum X-Content-Type-Options na fonte"
		if ok {
			ev = "X-Content-Type-Options: " + v
		}
		brecha("sem-xcto", "media", 6, "Sem X-Content-Type-Options: nosniff", ev,
			"X-Content-Type-Options: nosniff")
	} else {
		f.Acertos = append(f.Acertos, "X-Content-Type-Options: nosniff")
	}
	_, temXFO := h["X-Frame-Options"]
	if !temXFO && !strings.Contains(strings.ToLower(csp), "frame-ancestors") {
		brecha("sem-protecao-frame", "media", 6, "Sem proteção contra clickjacking",
			"nem X-Frame-Options nem frame-ancestors no CSP",
			"X-Frame-Options: DENY (ou frame-ancestors 'none' no CSP)")
	} else {
		f.Acertos = append(f.Acertos, "proteção contra clickjacking presente")
	}
	if _, ok := h["Referrer-Policy"]; !ok {
		brecha("sem-referrer-policy", "baixa", 4, "Sem Referrer-Policy",
			"URLs internas podem vazar no header Referer",
			"Referrer-Policy: strict-origin-when-cross-origin")
	} else {
		f.Acertos = append(f.Acertos, "Referrer-Policy presente")
	}
	if _, ok := h["Permissions-Policy"]; !ok {
		brecha("sem-permissions-policy", "baixa", 4, "Sem Permissions-Policy",
			"câmera/microfone/geolocalização sem trava explícita",
			"Permissions-Policy: camera=(), microphone=(), geolocation=()")
	} else {
		f.Acertos = append(f.Acertos, "Permissions-Policy presente")
	}

	// --- Exposição de versão ---
	if v, ok := h["Server"]; ok && regexp.MustCompile(`\d`).MatchString(v) {
		brecha("exposicao-server", "baixa", 3, "Server expõe versão",
			"Server: "+v, "oculte a versão (server_tokens off / equivalente)")
	}
	if v, ok := h["X-Powered-By"]; ok {
		brecha("exposicao-powered-by", "baixa", 3, "X-Powered-By expõe a stack",
			"X-Powered-By: "+v, "remova o header (ex.: app.disable('x-powered-by'))")
	}
	if cookie, ok := h["Set-Cookie"]; ok {
		baixo := strings.ToLower(cookie)
		if !strings.Contains(baixo, "httponly") || !strings.Contains(baixo, "secure") ||
			!strings.Contains(baixo, "samesite") {
			brecha("cookie-sem-travas", "media", 6, "Cookie sem HttpOnly/Secure/SameSite completos",
				"Set-Cookie: "+cookie,
				"Set-Cookie: …; HttpOnly; Secure; SameSite=Lax")
		} else {
			f.Acertos = append(f.Acertos, "cookie com HttpOnly, Secure e SameSite")
		}
	}

	// Ordem estável: severidade, depois desconto, depois regra.
	peso := map[string]int{"critica": 0, "alta": 1, "media": 2, "baixa": 3}
	sort.SliceStable(f.Achados, func(i, j int) bool {
		if peso[f.Achados[i].Severidade] != peso[f.Achados[j].Severidade] {
			return peso[f.Achados[i].Severidade] < peso[f.Achados[j].Severidade]
		}
		if f.Achados[i].Desconto != f.Achados[j].Desconto {
			return f.Achados[i].Desconto > f.Achados[j].Desconto
		}
		return f.Achados[i].Regra < f.Achados[j].Regra
	})
	f.Nota = 100 - desconto
	if f.Nota < 0 {
		f.Nota = 0
	}
	f.Conceito = Conceito(float64(f.Nota))
	return f
}

// Consolidar monta o relatório: nota = média simples das fontes.
func Consolidar(projeto, origem string, fontes []Fonte) Relatorio {
	rel := Relatorio{Projeto: projeto, Origem: origem, Fontes: fontes, SemRede: true}
	if len(fontes) == 0 {
		rel.Conceito = Conceito(0)
		rel.Veredito = "Nenhuma fonte com headers foi encontrada — nada para vigiar."
		return rel
	}
	soma := 0
	pior := fontes[0]
	for _, f := range fontes {
		soma += f.Nota
		if f.Nota < pior.Nota {
			pior = f
		}
		for _, a := range f.Achados {
			rel.Achados++
			switch a.Severidade {
			case "critica":
				rel.Criticos++
			case "alta":
				rel.Altos++
			case "media":
				rel.Medios++
			case "baixa":
				rel.Baixos++
			}
		}
	}
	rel.Nota = float64(soma) / float64(len(fontes))
	rel.Conceito = Conceito(rel.Nota)
	if rel.Achados == 0 {
		rel.Veredito = fmt.Sprintf("Muralha íntegra: nenhuma brecha nas %d fonte(s).", len(fontes))
	} else {
		rel.Veredito = fmt.Sprintf("Reforce primeiro %s (%d/100 — %s): é a pedra mais solta da muralha.",
			pior.Nome, pior.Nota, pior.Conceito)
	}
	return rel
}

func fmtNota(v float64) string {
	s := strconv.FormatFloat(v, 'f', 1, 64)
	return strings.Replace(s, ".", ",", 1)
}
