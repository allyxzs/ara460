// Gráfico SVG gerado pelo código a partir da demo — byte a byte
// reproduzível (conferido no CI com diff).
package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha as notas das fontes da demo como torres da
// muralha: altura = nota, ameias no topo, estandarte com o conceito.
func GraficoSVG(rel Relatorio) string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460" role="img" aria-label="Notas das fontes da demo do ARA 460 Muralha">` + "\n")
	b.WriteString(`<rect width="820" height="460" fill="#1d2436"/>` + "\n")
	b.WriteString(`<circle cx="716" cy="62" r="26" fill="#e8dcc0"/><circle cx="706" cy="54" r="22" fill="#1d2436"/>` + "\n")
	b.WriteString(`<text x="40" y="52" font-family="Georgia,serif" font-size="27" fill="#f0e6cf">ARA 460 Muralha — notas da demo</text>` + "\n")
	b.WriteString(fmt.Sprintf(`<text x="40" y="80" font-family="Georgia,serif" font-size="15" fill="#b9c0d4">média %s/100 · %s · %d achados (%d crítico) · sem rede</text>`+"\n",
		fmtNota(rel.Nota), rel.Conceito, rel.Achados, rel.Criticos))
	cores := []string{"#b3402e", "#3e7d4e", "#c98a2d"}
	base := 392
	for i, f := range rel.Fontes {
		x := 90 + i*240
		altura := f.Nota * 250 / 100
		if altura < 14 {
			altura = 14
		}
		y := base - altura
		cor := cores[i%len(cores)]
		// Torre de pedra com fiadas e ameias.
		b.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="150" height="%d" fill="#8d8577" stroke="#5d564a" stroke-width="2"/>`+"\n", x, y, altura))
		for fy := y + 22; fy < base-6; fy += 22 {
			b.WriteString(fmt.Sprintf(`<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#6f675b" stroke-width="2"/>`+"\n", x, fy, x+150, fy))
		}
		for a := 0; a < 5; a++ {
			b.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="20" height="16" fill="#8d8577" stroke="#5d564a" stroke-width="2"/>`+"\n", x+a*32, y-16))
		}
		// Estandarte com a nota.
		b.WriteString(fmt.Sprintf(`<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#3a3128" stroke-width="4"/>`+"\n", x+75, y-16, x+75, y-64))
		b.WriteString(fmt.Sprintf(`<path d="M %d %d h 74 l -14 13 l 14 13 h -74 z" fill="%s"/>`+"\n", x+75, y-64, cor))
		b.WriteString(fmt.Sprintf(`<text x="%d" y="%d" font-family="Georgia,serif" font-size="17" font-weight="bold" fill="#f7efdb">%d</text>`+"\n", x+84, y-46, f.Nota))
		// Janela acesa ou brecha conforme a nota.
		janela := "#f2c14e"
		if f.Nota < 50 {
			janela = "#2b2b2b"
		}
		b.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="18" height="30" rx="9" fill="%s"/>`+"\n", x+66, y+18, janela))
		b.WriteString(fmt.Sprintf(`<text x="%d" y="%d" text-anchor="middle" font-family="Georgia,serif" font-size="15" fill="#f0e6cf">%s</text>`+"\n", x+75, base+26, f.Nome))
		b.WriteString(fmt.Sprintf(`<text x="%d" y="%d" text-anchor="middle" font-family="Georgia,serif" font-size="13" fill="#b9c0d4">%s · %d achados</text>`+"\n", x+75, base+46, f.Conceito, len(f.Achados)))
	}
	b.WriteString(fmt.Sprintf(`<rect x="0" y="%d" width="820" height="68" fill="#141926"/>`+"\n", base))
	b.WriteString(`</svg>` + "\n")
	return b.String()
}
