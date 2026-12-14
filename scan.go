// Scan local somente leitura: percorre a pasta indicada, lê configs
// e respostas salvas e audita cada fonte. Nunca faz requisição de
// rede, nunca escreve na pasta escaneada, ignora .env e binários.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	maxArquivos = 200
	maxTamanho  = 512 << 10 // 512 KiB por arquivo
)

var extensoes = map[string]bool{
	".conf": true, ".http": true, ".txt": true, ".json": true,
	".js": true, ".ts": true, ".mjs": true, ".go": true, ".py": true,
	".yaml": true, ".yml": true, ".toml": true, ".ini": true,
	".headers": true, ".md": false,
}

var nomesConhecidos = map[string]bool{
	"nginx.conf": true, ".htaccess": true, "apache2.conf": true,
	"httpd.conf": true, "headers": true, "_headers": true,
}

var pastasIgnoradas = map[string]bool{
	".git": true, "node_modules": true, "vendor": true,
	"dist": true, "build": true, ".next": true, "__pycache__": true,
}

func candidato(nome string) bool {
	baixo := strings.ToLower(nome)
	if baixo == ".env" || strings.HasPrefix(baixo, ".env.") {
		return false // segredos não são lidos, nem para auditar
	}
	if nomesConhecidos[baixo] {
		return true
	}
	return extensoes[strings.ToLower(filepath.Ext(baixo))]
}

// Escanear audita um arquivo ou uma pasta local.
func Escanear(caminho string) (Relatorio, error) {
	info, err := os.Stat(caminho)
	if err != nil {
		return Relatorio{}, fmt.Errorf("caminho não encontrado: %s", caminho)
	}
	var arquivos []string
	if !info.IsDir() {
		arquivos = []string{caminho}
	} else {
		err = filepath.WalkDir(caminho, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if pastasIgnoradas[d.Name()] && p != caminho {
					return filepath.SkipDir
				}
				return nil
			}
			if candidato(d.Name()) {
				arquivos = append(arquivos, p)
			}
			return nil
		})
		if err != nil {
			return Relatorio{}, err
		}
	}
	sort.Strings(arquivos)
	if len(arquivos) > maxArquivos {
		arquivos = arquivos[:maxArquivos]
	}
	var fontes []Fonte
	for _, arq := range arquivos {
		dados, err := lerLimitado(arq)
		if err != nil || dados == "" {
			continue
		}
		if len(ExtrairHeaders(dados)) == 0 {
			continue // sem headers reconhecidos: não é fonte auditável
		}
		nome := arq
		if info.IsDir() {
			if rel, err := filepath.Rel(caminho, arq); err == nil {
				nome = rel
			}
		} else {
			nome = filepath.Base(arq)
		}
		fontes = append(fontes, Auditar(nome, dados))
	}
	if len(fontes) == 0 {
		return Relatorio{}, fmt.Errorf(
			"nenhuma fonte com headers de CORS/segurança em %s (procuro configs e respostas salvas; nada foi requisitado à rede)", caminho)
	}
	projeto := filepath.Base(filepath.Clean(caminho))
	return Consolidar(projeto, "scan local de "+caminho+" (somente leitura, sem rede)", fontes), nil
}

func lerLimitado(caminho string) (string, error) {
	info, err := os.Stat(caminho)
	if err != nil {
		return "", err
	}
	if info.Size() > maxTamanho {
		return "", fmt.Errorf("arquivo grande demais, ignorado: %s", caminho)
	}
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return "", err
	}
	for _, b := range dados {
		if b == 0 {
			return "", fmt.Errorf("binário ignorado: %s", caminho)
		}
	}
	return string(dados), nil
}
