package main

import (
	"fmt"
	"strings"
)

// Gráfico SVG determinístico: membros por comunidade de prática.
func graficoSVG() string {
	r := demo()
	altura := 120 + len(r.Comunidades)*52
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"760\" height=\"%d\" viewBox=\"0 0 760 %d\">\n", altura, altura)
	fmt.Fprintf(&b, "<rect width=\"760\" height=\"%d\" rx=\"18\" fill=\"#14181d\"/>\n", altura)
	b.WriteString("<text x=\"36\" y=\"48\" font-family=\"sans-serif\" font-size=\"24\" font-weight=\"bold\" fill=\"#eef6f8\">ARA 275 · Comunidades de prática</text>\n")
	fmt.Fprintf(&b, "<text x=\"36\" y=\"76\" font-family=\"sans-serif\" font-size=\"14\" fill=\"#8fa3ad\">%d profissionais em %d áreas · simulação local</text>\n", r.TotalProfiss, r.TotalAreas)
	for i, c := range r.Comunidades {
		y := 104 + i*52
		w := c.Membros * 110
		fmt.Fprintf(&b, "<text x=\"36\" y=\"%d\" font-family=\"sans-serif\" font-size=\"14\" fill=\"#d7e6eb\">%s (%d mentores · %d casos abertos)</text>\n", y+16, c.Area, c.Mentores, c.CasosAbertos)
		fmt.Fprintf(&b, "<rect x=\"36\" y=\"%d\" width=\"440\" height=\"14\" rx=\"7\" fill=\"#232a31\"/>\n", y+24)
		fmt.Fprintf(&b, "<rect x=\"36\" y=\"%d\" width=\"%d\" height=\"14\" rx=\"7\" fill=\"#22d3ee\"/>\n", y+24, w)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" font-family=\"sans-serif\" font-size=\"14\" font-weight=\"bold\" fill=\"#22d3ee\">%d</text>\n", 48+w, y+37, c.Membros)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
