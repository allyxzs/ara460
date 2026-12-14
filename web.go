// Muralha web: servidor apenas em 127.0.0.1, API JSON com
// 200/400/404/405 e a interface-objeto (muralha medieval com torres,
// ameias, estandartes e portão). Sem CDN, fontes do sistema.
// A API só audita texto enviado pelo navegador local ou pastas do
// disco — nenhuma requisição de rede de saída é feita.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// Servir sobe a muralha somente no loopback.
func Servir(porta int) error {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", porta))
	if err != nil {
		return fmt.Errorf("não consegui abrir 127.0.0.1:%d: %w", porta, err)
	}
	fmt.Printf("🏰 ARA 460 Muralha em http://127.0.0.1:%d (somente local, Ctrl+C para baixar a ponte levadiça)\n", porta)
	srv := &http.Server{Handler: NovoHandler(), ReadHeaderTimeout: 5 * time.Second}
	return srv.Serve(ln)
}

// NovoHandler monta as rotas (testável sem abrir porta).
func NovoHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", pagina)
	mux.HandleFunc("/api/demo", apiDemo)
	mux.HandleFunc("/api/saude", apiSaude)
	mux.HandleFunc("/api/auditar", apiAuditar)
	mux.HandleFunc("/api/scan", apiScan)
	mux.HandleFunc("/api/", apiNaoEncontrada)
	return mux
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	// A própria muralha pratica o que prega.
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, mensagem string) {
	escreverJSON(w, status, map[string]string{"erro": mensagem})
}

func apiDemo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		erroJSON(w, http.StatusMethodNotAllowed, "método não permitido: use GET")
		return
	}
	escreverJSON(w, http.StatusOK, RelatorioDemo())
}

func apiSaude(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		erroJSON(w, http.StatusMethodNotAllowed, "método não permitido: use GET")
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"ok": true, "servico": "ara460-muralha", "sem_rede": true,
	})
}

// apiAuditar recebe texto colado (resposta salva/config) e audita.
func apiAuditar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		erroJSON(w, http.StatusMethodNotAllowed, "método não permitido: use POST")
		return
	}
	corpo, err := io.ReadAll(io.LimitReader(r.Body, 256<<10))
	if err != nil {
		erroJSON(w, http.StatusBadRequest, "corpo ilegível")
		return
	}
	var pedido struct {
		Nome     string `json:"nome"`
		Conteudo string `json:"conteudo"`
	}
	if err := json.Unmarshal(corpo, &pedido); err != nil {
		erroJSON(w, http.StatusBadRequest, `JSON inválido: esperado {"nome": "...", "conteudo": "..."}`)
		return
	}
	if strings.TrimSpace(pedido.Conteudo) == "" {
		erroJSON(w, http.StatusBadRequest, "conteudo vazio: cole uma resposta salva ou config local")
		return
	}
	nome := strings.TrimSpace(pedido.Nome)
	if nome == "" {
		nome = "texto-colado"
	}
	fonte := Auditar(nome, pedido.Conteudo)
	escreverJSON(w, http.StatusOK, Consolidar(nome, "texto colado na muralha (sem rede)", []Fonte{fonte}))
}

func apiScan(w http.ResponseWriter, r *http.Request) {
	var caminho string
	switch r.Method {
	case http.MethodGet:
		caminho = strings.TrimSpace(r.URL.Query().Get("path"))
	case http.MethodPost:
		corpo, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
		if err != nil {
			erroJSON(w, http.StatusBadRequest, "corpo ilegível")
			return
		}
		var pedido struct {
			Path    string `json:"path"`
			Caminho string `json:"caminho"`
		}
		if err := json.Unmarshal(corpo, &pedido); err != nil {
			erroJSON(w, http.StatusBadRequest, `JSON inválido: esperado {"path": "<pasta local>"}`)
			return
		}
		caminho = strings.TrimSpace(pedido.Path)
		if caminho == "" {
			caminho = strings.TrimSpace(pedido.Caminho)
		}
	default:
		w.Header().Set("Allow", "GET, POST")
		erroJSON(w, http.StatusMethodNotAllowed, "método não permitido: use GET ou POST")
		return
	}
	if caminho == "" {
		erroJSON(w, http.StatusBadRequest, `informe a pasta local: ?path=<pasta> ou {"path": "<pasta>"}`)
		return
	}
	rel, err := Escanear(caminho)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	escreverJSON(w, http.StatusOK, rel)
}

func apiNaoEncontrada(w http.ResponseWriter, r *http.Request) {
	erroJSON(w, http.StatusNotFound, "rota não encontrada: "+r.URL.Path)
}

func pagina(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erroJSON(w, http.StatusNotFound, "página não encontrada: "+r.URL.Path)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		erroJSON(w, http.StatusMethodNotAllowed, "método não permitido: use GET")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	_, _ = io.WriteString(w, paginaHTML)
}
