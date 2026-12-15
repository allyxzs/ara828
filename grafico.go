package main

import (
	"fmt"
	"strings"
)

// graficoSVG emoldura a obra demo do campo de fluxo ("Correnteza",
// semente 828) como peça de galeria, com plaqueta de museu. Gerado
// pelo próprio código, determinístico byte a byte.
func graficoSVG() string {
	obra, _ := Gerar("fluxo", 828, "oceano")
	// encaixa o SVG da obra (760×520) dentro da moldura, deslocado
	miolo := strings.TrimPrefix(obra.SVG, fmt.Sprintf(
		"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\">\n",
		larguraObra, alturaObra, larguraObra, alturaObra))
	miolo = strings.TrimSuffix(miolo, "</svg>\n")

	var b strings.Builder
	b.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"820\" height=\"640\" viewBox=\"0 0 820 640\">\n")
	b.WriteString("<rect width=\"820\" height=\"640\" fill=\"#e9e2d2\"/>\n")
	b.WriteString("<text x=\"30\" y=\"40\" font-family=\"Georgia,serif\" font-size=\"25\" fill=\"#3a2c1c\">ARA 828 · Arte Generativa — galeria</text>\n")
	// moldura dourada com passe-partout
	b.WriteString("<rect x=\"22\" y=\"56\" width=\"776\" height=\"536\" fill=\"#8a6a2f\"/>\n")
	b.WriteString("<rect x=\"30\" y=\"64\" width=\"760\" height=\"520\" fill=\"#f7f2e4\"/>\n")
	b.WriteString("<g transform=\"translate(30,64)\">\n")
	b.WriteString(miolo)
	b.WriteString("</g>\n")
	// plaqueta de museu
	b.WriteString("<rect x=\"300\" y=\"600\" width=\"220\" height=\"30\" fill=\"#fbf8ef\" stroke=\"#b8a888\"/>\n")
	fmt.Fprintf(&b, "<text x=\"410\" y=\"619\" text-anchor=\"middle\" font-family=\"Georgia,serif\" font-size=\"13\" fill=\"#3a2c1c\">“Correnteza” — campo de fluxo, semente 828, %d partículas</text>\n", obra.Elementos)
	b.WriteString("</svg>\n")
	return b.String()
}
