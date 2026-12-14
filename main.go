// ARA 460 Muralha — auditor local de CORS e headers de segurança.
// Slogan: "Nenhuma brecha sem vigia."
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const ajuda = `ARA 460 Muralha — auditor local de CORS e headers de segurança
“Nenhuma brecha sem vigia.”

Uso:
  ./bin/ara460 demo [--json]         audita o castelo-exemplo embutido
  ./bin/ara460 scan <pasta|arquivo> [--json]
                                     audita configs e respostas salvas locais
  ./bin/ara460 serve [--port N]      muralha web em 127.0.0.1:4600
  ./bin/ara460 grafico [arquivo]     regenera o gráfico SVG (padrão: assets/grafico.svg)
  ./bin/ara460 help                  esta ajuda

O que é vigiado (nota 0–100 por fonte, descontos nomeados):
  CORS curinga/credenciais/origem nula/reflexão · HSTS · CSP
  (unsafe-inline/eval/curinga) · X-Content-Type-Options ·
  clickjacking · Referrer-Policy · Permissions-Policy ·
  exposição de versão (Server/X-Powered-By) · cookies sem travas

100% local e privado: lê apenas arquivos do disco indicados por
você. Nunca faz requisição de rede — nem para "conferir" um site.
`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "ara460:", err)
		os.Exit(2)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Print(ajuda)
		return nil
	case "demo":
		jsonSaida, resto, err := extrairJSON(args[1:])
		if err != nil {
			return err
		}
		if len(resto) > 0 {
			return fmt.Errorf("demo não recebe argumentos: %s", strings.Join(resto, " "))
		}
		return imprimir(RelatorioDemo(), jsonSaida)
	case "scan":
		jsonSaida, resto, err := extrairJSON(args[1:])
		if err != nil {
			return err
		}
		if len(resto) != 1 {
			return fmt.Errorf("uso: scan <pasta|arquivo> [--json]")
		}
		rel, err := Escanear(resto[0])
		if err != nil {
			return err
		}
		return imprimir(rel, jsonSaida)
	case "serve":
		porta := 4600
		resto := args[1:]
		for len(resto) > 0 {
			if resto[0] == "--port" && len(resto) >= 2 {
				var p int
				if _, err := fmt.Sscan(resto[1], &p); err != nil || p < 1 || p > 65535 {
					return fmt.Errorf("porta inválida: %s", resto[1])
				}
				porta = p
				resto = resto[2:]
			} else {
				return fmt.Errorf("argumento desconhecido para serve: %s", resto[0])
			}
		}
		return Servir(porta)
	case "grafico":
		destino := filepath.Join("assets", "grafico.svg")
		if len(args) == 2 {
			destino = args[1]
		} else if len(args) > 2 {
			return fmt.Errorf("uso: grafico [arquivo]")
		}
		if dir := filepath.Dir(destino); dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
		}
		if err := os.WriteFile(destino, []byte(GraficoSVG(RelatorioDemo())), 0o644); err != nil {
			return err
		}
		fmt.Println("gráfico escrito em", destino)
		return nil
	default:
		return fmt.Errorf("comando desconhecido: %s (tente: help)", args[0])
	}
}

func extrairJSON(args []string) (bool, []string, error) {
	jsonSaida := false
	var resto []string
	for _, a := range args {
		switch a {
		case "--json":
			jsonSaida = true
		default:
			if strings.HasPrefix(a, "--") {
				return false, nil, fmt.Errorf("opção desconhecida: %s", a)
			}
			resto = append(resto, a)
		}
	}
	return jsonSaida, resto, nil
}

func imprimir(rel Relatorio, jsonSaida bool) error {
	if jsonSaida {
		dados, err := json.MarshalIndent(rel, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(dados))
		return nil
	}
	fmt.Printf("🏰 ARA 460 Muralha — vigia de %s\n", rel.Projeto)
	fmt.Printf("   fonte: %s\n\n", rel.Origem)
	for _, f := range rel.Fontes {
		fmt.Printf("  %-24s %3d/100  %-14s (%s, %d achados)\n",
			f.Nome, f.Nota, f.Conceito, f.Tipo, len(f.Achados))
		for _, a := range f.Achados {
			fmt.Printf("      ✕ [%-7s −%2d] %s\n", a.Severidade, a.Desconto, a.Titulo)
			fmt.Printf("                 evidência: %s\n", a.Evidencia)
			fmt.Printf("                 correção:  %s\n", a.Correcao)
		}
		for _, acerto := range f.Acertos {
			fmt.Printf("      ✓ %s\n", acerto)
		}
	}
	fmt.Printf("\n  NOTA %s/100 — %s · %d achados (%d crítico, %d altos, %d médios, %d baixos)\n",
		fmtNota(rel.Nota), rel.Conceito, rel.Achados, rel.Criticos, rel.Altos, rel.Medios, rel.Baixos)
	fmt.Printf("  %s\n", rel.Veredito)
	return nil
}
