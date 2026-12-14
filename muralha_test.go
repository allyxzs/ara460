package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDemoDeterministica(t *testing.T) {
	rel := RelatorioDemo()
	if rel.Nota != 66.0 || rel.Conceito != "Vigiada" {
		t.Fatalf("média = %v %s, esperado 66 Vigiada", rel.Nota, rel.Conceito)
	}
	esperado := []struct {
		nome     string
		nota     int
		conceito string
		achados  int
	}{
		{"resposta-salva.http", 20, "Ruína", 11},
		{"nginx.conf", 100, "Fortaleza", 0},
		{"cors.json", 78, "Guarnecida", 5},
	}
	if len(rel.Fontes) != len(esperado) {
		t.Fatalf("fontes = %d", len(rel.Fontes))
	}
	for i, e := range esperado {
		f := rel.Fontes[i]
		if f.Nome != e.nome || f.Nota != e.nota || f.Conceito != e.conceito || len(f.Achados) != e.achados {
			t.Errorf("fonte %d = %s %d %s %d achados, esperado %+v",
				i, f.Nome, f.Nota, f.Conceito, len(f.Achados), e)
		}
	}
	if rel.Achados != 16 || rel.Criticos != 1 || !rel.SemRede {
		t.Errorf("totais = %d achados, %d críticos, semRede=%v", rel.Achados, rel.Criticos, rel.SemRede)
	}
	if !strings.Contains(rel.Veredito, "resposta-salva.http") {
		t.Errorf("veredito deveria nomear a pior fonte: %s", rel.Veredito)
	}
	// Determinismo: duas demos, mesmo JSON byte a byte.
	a, _ := json.Marshal(RelatorioDemo())
	b, _ := json.Marshal(RelatorioDemo())
	if string(a) != string(b) {
		t.Error("demo não determinística")
	}
}

func TestRegrasCORS(t *testing.T) {
	casos := []struct {
		nome, texto, regra string
	}{
		{"curinga", "Access-Control-Allow-Origin: *\n", "cors-curinga"},
		{"credenciais", "Access-Control-Allow-Origin: *\nAccess-Control-Allow-Credentials: true\n", "cors-curinga-com-credenciais"},
		{"nula", "Access-Control-Allow-Origin: null\n", "cors-origem-nula"},
		{"reflete", "res.setHeader('Access-Control-Allow-Origin', req.headers.origin)\n", "cors-reflete-origem"},
		{"headers curinga", "Access-Control-Allow-Origin: https://a.exemplo.com\nAccess-Control-Allow-Credentials: true\nAccess-Control-Allow-Headers: *\nVary: Origin\n", "cors-headers-curinga-com-credenciais"},
		{"sem vary", "Access-Control-Allow-Origin: https://a.exemplo.com\n", "sem-vary-origin"},
	}
	for _, c := range casos {
		f := Auditar("x.http", c.texto)
		achou := false
		for _, a := range f.Achados {
			if a.Regra == c.regra {
				achou = true
			}
		}
		if !achou {
			t.Errorf("%s: regra %s não disparou (%+v)", c.nome, c.regra, f.Achados)
		}
	}
}

func TestRegrasHeaders(t *testing.T) {
	f := Auditar("x.http", "HTTP/1.1 200 OK\nContent-Type: text/html\n")
	regras := map[string]bool{}
	for _, a := range f.Achados {
		regras[a.Regra] = true
	}
	for _, r := range []string{"sem-hsts", "sem-csp", "sem-xcto",
		"sem-protecao-frame", "sem-referrer-policy", "sem-permissions-policy"} {
		if !regras[r] {
			t.Errorf("regra %s deveria disparar", r)
		}
	}
	// CSP perigoso + cookie sem travas + exposição.
	g := Auditar("x.http", "Content-Security-Policy: default-src *; script-src 'unsafe-eval'\n"+
		"Set-Cookie: sessao=abc; Path=/\nX-Powered-By: PHP/8.2\nServer: Apache/2.4\n")
	regras = map[string]bool{}
	for _, a := range g.Achados {
		regras[a.Regra] = true
	}
	for _, r := range []string{"csp-curinga", "csp-unsafe-eval", "cookie-sem-travas",
		"exposicao-powered-by", "exposicao-server"} {
		if !regras[r] {
			t.Errorf("regra %s deveria disparar", r)
		}
	}
}

func TestParserFormatos(t *testing.T) {
	nginx := ExtrairHeaders(`add_header X-Frame-Options "DENY" always;`)
	if nginx["X-Frame-Options"] != "DENY" {
		t.Errorf("nginx: %v", nginx)
	}
	apache := ExtrairHeaders("Header always set X-Content-Type-Options \"nosniff\"\n")
	if apache["X-Content-Type-Options"] != "nosniff" {
		t.Errorf("apache: %v", apache)
	}
	codigo := ExtrairHeaders("app.use(cors({ origin: '*', credentials: true }))\n")
	if codigo["Access-Control-Allow-Origin"] != "*" ||
		codigo["Access-Control-Allow-Credentials"] != "true" {
		t.Errorf("cors js: %v", codigo)
	}
	py := ExtrairHeaders("CORSMiddleware(allow_origins=[\"https://app.exemplo.com\"], allow_credentials=True)\n")
	if py["Access-Control-Allow-Origin"] != "https://app.exemplo.com" ||
		py["Access-Control-Allow-Credentials"] != "true" {
		t.Errorf("cors py: %v", py)
	}
	goSet := ExtrairHeaders(`w.Header().Set("Referrer-Policy", "no-referrer")`)
	if goSet["Referrer-Policy"] != "no-referrer" {
		t.Errorf("go Set: %v", goSet)
	}
}

func TestScanPastaLocal(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "nginx.conf"), []byte(demoNginx), 0o644)
	os.WriteFile(filepath.Join(dir, "resposta.http"), []byte(demoResposta), 0o644)
	os.WriteFile(filepath.Join(dir, ".env"), []byte("Access-Control-Allow-Origin: *\n"), 0o600)
	os.WriteFile(filepath.Join(dir, "leia-me.txt"), []byte("sem headers aqui\n"), 0o644)
	rel, err := Escanear(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(rel.Fontes) != 2 {
		t.Fatalf("fontes = %d (%+v); .env e texto sem headers devem ficar fora", len(rel.Fontes), rel.Fontes)
	}
	if rel.Nota != 60.0 { // (100+20)/2
		t.Errorf("nota = %v, esperado 60", rel.Nota)
	}
	if _, err := Escanear(filepath.Join(dir, "nao-existe")); err == nil {
		t.Error("caminho inexistente deveria dar erro")
	}
	vazio := t.TempDir()
	if _, err := Escanear(vazio); err == nil {
		t.Error("pasta sem fontes deveria dar erro")
	}
}

func TestAPI(t *testing.T) {
	h := NovoHandler()
	pedir := func(metodo, alvo, corpo string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(metodo, alvo, strings.NewReader(corpo))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	if rec := pedir("GET", "/api/demo", ""); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), `"nota":66`) {
		t.Errorf("demo: %d %s", rec.Code, rec.Body.String())
	}
	if rec := pedir("GET", "/api/saude", ""); rec.Code != http.StatusOK {
		t.Errorf("saude: %d", rec.Code)
	}
	if rec := pedir("POST", "/api/auditar",
		`{"nome":"x.http","conteudo":"Access-Control-Allow-Origin: *\n"}`); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), "cors-curinga") {
		t.Errorf("auditar: %d %s", rec.Code, rec.Body.String())
	}
	if rec := pedir("POST", "/api/auditar", `{quebrado`); rec.Code != http.StatusBadRequest {
		t.Errorf("auditar JSON inválido: %d", rec.Code)
	}
	if rec := pedir("POST", "/api/auditar", `{"conteudo":"  "}`); rec.Code != http.StatusBadRequest {
		t.Errorf("auditar vazio: %d", rec.Code)
	}
	if rec := pedir("GET", "/api/scan", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("scan sem path: %d", rec.Code)
	}
	if rec := pedir("GET", "/api/inexistente", ""); rec.Code != http.StatusNotFound {
		t.Errorf("404: %d", rec.Code)
	}
	if rec := pedir("DELETE", "/api/demo", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("405 demo: %d", rec.Code)
	}
	if rec := pedir("GET", "/api/auditar", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("405 auditar: %d", rec.Code)
	}
	if rec := pedir("GET", "/", ""); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), "MURALHA") ||
		strings.Contains(rec.Body.String(), "https://cdn") {
		t.Errorf("página: %d", rec.Code)
	}
	if rec := pedir("GET", "/nada", ""); rec.Code != http.StatusNotFound {
		t.Errorf("página 404: %d", rec.Code)
	}
}

func TestGraficoByteAByte(t *testing.T) {
	svg := GraficoSVG(RelatorioDemo())
	dados, err := os.ReadFile(filepath.Join("assets", "grafico.svg"))
	if err != nil {
		t.Fatal(err)
	}
	if svg != string(dados) {
		t.Error("assets/grafico.svg difere do gerado pelo código (rode: ./bin/ara460 grafico)")
	}
	for _, trecho := range []string{"resposta-salva.http", "nginx.conf", "cors.json", "66,0"} {
		if !strings.Contains(svg, trecho) {
			t.Errorf("gráfico sem %q", trecho)
		}
	}
}

func TestConceitos(t *testing.T) {
	casos := map[float64]string{100: "Fortaleza", 90: "Fortaleza", 78: "Guarnecida",
		66: "Vigiada", 30: "Brecha aberta", 20: "Ruína", 0: "Ruína"}
	for nota, esperado := range casos {
		if Conceito(nota) != esperado {
			t.Errorf("Conceito(%v) = %s, esperado %s", nota, Conceito(nota), esperado)
		}
	}
}

func TestCLI(t *testing.T) {
	if err := executar([]string{"help"}); err != nil {
		t.Error(err)
	}
	if err := executar([]string{"demo", "--json"}); err != nil {
		t.Error(err)
	}
	if err := executar([]string{"comando-que-nao-existe"}); err == nil {
		t.Error("comando desconhecido deveria dar erro")
	}
	if err := executar([]string{"scan"}); err == nil {
		t.Error("scan sem caminho deveria dar erro")
	}
	destino := filepath.Join(t.TempDir(), "g.svg")
	if err := executar([]string{"grafico", destino}); err != nil {
		t.Fatal(err)
	}
	dados, _ := os.ReadFile(destino)
	if string(dados) != GraficoSVG(RelatorioDemo()) {
		t.Error("grafico via CLI difere do gerado")
	}
}

func TestScanArquivoUnico(t *testing.T) {
	dir := t.TempDir()
	arq := filepath.Join(dir, "resposta.http")
	os.WriteFile(arq, []byte(demoResposta), 0o644)
	rel, err := Escanear(arq)
	if err != nil {
		t.Fatal(err)
	}
	if len(rel.Fontes) != 1 || rel.Fontes[0].Nota != 20 || rel.Fontes[0].Nome != "resposta.http" {
		t.Errorf("scan de arquivo: %+v", rel.Fontes)
	}
}

func TestSemCORSNaoPenaliza(t *testing.T) {
	// Fonte sem CORS e com todos os headers: muralha íntegra.
	f := Auditar("nginx.conf", strings.Replace(demoNginx,
		`add_header Access-Control-Allow-Origin "https://app.exemplo.com.br" always;`, "", 1))
	for _, a := range f.Achados {
		if strings.HasPrefix(a.Regra, "cors-") || a.Regra == "sem-vary-origin" {
			t.Errorf("sem CORS não deveria gerar %s", a.Regra)
		}
	}
}

func TestCookieComTravas(t *testing.T) {
	f := Auditar("x.http", "Set-Cookie: sessao=abc; HttpOnly; Secure; SameSite=Lax\n")
	for _, a := range f.Achados {
		if a.Regra == "cookie-sem-travas" {
			t.Error("cookie com travas não deveria ser achado")
		}
	}
}
