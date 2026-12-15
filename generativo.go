// ARA 828 · Arte Generativa — sistemas que criam arte ao vivo.
// Quatro sistemas determinísticos por semente, todos gerando SVG só
// com a biblioteca padrão do Go: campo de fluxo (flow field com ruído
// de valor próprio), L-system (plantas fractais), autômato celular
// (Regras 30/110) e Voronoi (células por força bruta em grade).
package main

import (
	"fmt"
	"math"
	"strings"
)

// --- gerador determinístico (splitmix64) ---

type sorteio struct{ estado uint64 }

func novoSorteio(semente uint64) *sorteio { return &sorteio{estado: semente} }

func (s *sorteio) proximo() uint64 {
	s.estado += 0x9E3779B97F4A7C15
	z := s.estado
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

// flutuante em [0,1)
func (s *sorteio) flutuante() float64 {
	return float64(s.proximo()>>11) / float64(1<<53)
}

func (s *sorteio) intervalo(min, max float64) float64 {
	return min + s.flutuante()*(max-min)
}

// --- paletas ---

type paleta struct {
	Nome    string
	Fundo   string
	Cores   []string
	Moldura string
}

var paletas = map[string]paleta{
	"oceano":     {"Oceano", "#0b2239", []string{"#7fd1e8", "#3fa7c4", "#e8f6f9", "#f2c14e", "#2e7d9b"}, "#5a3d1e"},
	"por-do-sol": {"Pôr do sol", "#2b1530", []string{"#ff9e5e", "#e4572e", "#f2d16b", "#c94f7c", "#ffe8d6"}, "#3a2610"},
	"floresta":   {"Floresta", "#16281c", []string{"#8fce6e", "#3f7d44", "#e6f2d8", "#d9a441", "#5ea86b"}, "#4a3220"},
	"tinta":      {"Tinta e papel", "#f4ecd9", []string{"#22304a", "#8c2f39", "#38618c", "#5a4632", "#b7950b"}, "#6b4423"},
}

var nomesPaletas = []string{"oceano", "por-do-sol", "floresta", "tinta"}

var sistemas = []string{"fluxo", "lsystem", "automato", "voronoi"}

func nomeSistema(s string) string {
	switch s {
	case "fluxo":
		return "Campo de fluxo"
	case "lsystem":
		return "L-system (planta fractal)"
	case "automato":
		return "Autômato celular"
	case "voronoi":
		return "Voronoi"
	}
	return s
}

// Obra é o resultado de um sistema: o SVG e suas estatísticas.
type Obra struct {
	Sistema   string `json:"sistema"`
	Nome      string `json:"nome"`
	Semente   uint64 `json:"semente"`
	Paleta    string `json:"paleta"`
	Elementos int    `json:"elementos"` // traços/segmentos/células desenhados
	Detalhe   string `json:"detalhe"`
	SVG       string `json:"svg,omitempty"`
}

const (
	larguraObra = 760
	alturaObra  = 520
)

func cabecalhoSVG(p paleta, titulo string) *strings.Builder {
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\">\n",
		larguraObra, alturaObra, larguraObra, alturaObra)
	fmt.Fprintf(&b, "<rect width=\"%d\" height=\"%d\" fill=\"%s\"/>\n", larguraObra, alturaObra, p.Fundo)
	fmt.Fprintf(&b, "<title>%s</title>\n", titulo)
	return &b
}

// Gerar roda um sistema com semente e paleta e devolve a obra em SVG.
func Gerar(sistema string, semente uint64, nomePaleta string) (Obra, error) {
	p, ok := paletas[nomePaleta]
	if !ok {
		return Obra{}, fmt.Errorf("paleta desconhecida: %s (use %s)", nomePaleta, strings.Join(nomesPaletas, ", "))
	}
	switch sistema {
	case "fluxo":
		return gerarFluxo(semente, p, nomePaleta), nil
	case "lsystem":
		return gerarLSystem(semente, p, nomePaleta), nil
	case "automato":
		return gerarAutomato(semente, p, nomePaleta), nil
	case "voronoi":
		return gerarVoronoi(semente, p, nomePaleta), nil
	}
	return Obra{}, fmt.Errorf("sistema desconhecido: %s (use %s)", sistema, strings.Join(sistemas, ", "))
}

// --- 1. campo de fluxo: ruído de valor próprio + partículas ---

// ruido é um campo de valores aleatórios numa grade, interpolado
// suavemente (smoothstep) — o "vento" que guia as partículas.
type ruido struct {
	grade   []float64
	colunas int
	linhas  int
}

func novoRuido(s *sorteio, colunas, linhas int) *ruido {
	r := &ruido{colunas: colunas, linhas: linhas, grade: make([]float64, colunas*linhas)}
	for i := range r.grade {
		r.grade[i] = s.flutuante()
	}
	return r
}

func suave(t float64) float64 { return t * t * (3 - 2*t) }

func (r *ruido) valor(x, y float64) float64 {
	gx := math.Max(0, math.Min(float64(r.colunas)-1.001, x*float64(r.colunas-1)))
	gy := math.Max(0, math.Min(float64(r.linhas)-1.001, y*float64(r.linhas-1)))
	x0, y0 := int(gx), int(gy)
	fx, fy := suave(gx-float64(x0)), suave(gy-float64(y0))
	v00 := r.grade[y0*r.colunas+x0]
	v10 := r.grade[y0*r.colunas+x0+1]
	v01 := r.grade[(y0+1)*r.colunas+x0]
	v11 := r.grade[(y0+1)*r.colunas+x0+1]
	return v00*(1-fx)*(1-fy) + v10*fx*(1-fy) + v01*(1-fx)*fy + v11*fx*fy
}

func gerarFluxo(semente uint64, p paleta, nomePaleta string) Obra {
	s := novoSorteio(semente)
	campo := novoRuido(s, 9, 7)
	b := cabecalhoSVG(p, fmt.Sprintf("Campo de fluxo, semente %d", semente))
	const particulas = 220
	const passos = 46
	for i := 0; i < particulas; i++ {
		x := s.intervalo(0, larguraObra)
		y := s.intervalo(0, alturaObra)
		cor := p.Cores[i%len(p.Cores)]
		var pontos strings.Builder
		for k := 0; k < passos; k++ {
			fmt.Fprintf(&pontos, "%.1f,%.1f ", x, y)
			angulo := campo.valor(x/larguraObra, y/alturaObra) * math.Pi * 4
			x += math.Cos(angulo) * 7
			y += math.Sin(angulo) * 7
			if x < -20 || x > larguraObra+20 || y < -20 || y > alturaObra+20 {
				break
			}
		}
		fmt.Fprintf(b, "<polyline points=\"%s\" fill=\"none\" stroke=\"%s\" stroke-width=\"1.6\" opacity=\"0.72\" stroke-linecap=\"round\"/>\n",
			strings.TrimSpace(pontos.String()), cor)
	}
	b.WriteString("</svg>\n")
	return Obra{
		Sistema: "fluxo", Nome: nomeSistema("fluxo"), Semente: semente, Paleta: nomePaleta,
		Elementos: particulas,
		Detalhe:   fmt.Sprintf("%d partículas seguindo o ruído de valor (grade 9×7), até %d passos cada", particulas, passos),
		SVG:       b.String(),
	}
}

// --- 2. L-system: gramática que vira planta fractal ---

func expandirLSystem(axioma string, regras map[rune]string, iteracoes int) string {
	atual := axioma
	for i := 0; i < iteracoes; i++ {
		var prox strings.Builder
		for _, c := range atual {
			if sub, ok := regras[c]; ok {
				prox.WriteString(sub)
			} else {
				prox.WriteRune(c)
			}
		}
		atual = prox.String()
	}
	return atual
}

func gerarLSystem(semente uint64, p paleta, nomePaleta string) Obra {
	s := novoSorteio(semente)
	// a semente escolhe o ângulo de ramificação e a iteração
	anguloGraus := 18 + s.flutuante()*16 // 18°..34°
	iteracoes := 5
	regras := map[rune]string{'X': "F+[[X]-X]-F[-FX]+X", 'F': "FF"}
	programa := expandirLSystem("X", regras, iteracoes)
	b := cabecalhoSVG(p, fmt.Sprintf("L-system, semente %d", semente))
	type estado struct{ x, y, ang float64 }
	atual := estado{larguraObra / 2, alturaObra - 18, -math.Pi / 2}
	var pilha []estado
	passo := 7.2
	segmentos := 0
	profundidade := 0
	for _, c := range programa {
		switch c {
		case 'F':
			nx := atual.x + math.Cos(atual.ang)*passo
			ny := atual.y + math.Sin(atual.ang)*passo
			cor := p.Cores[min(profundidade, len(p.Cores)-1)]
			largura := math.Max(0.7, 3.2-float64(profundidade)*0.55)
			fmt.Fprintf(b, "<line x1=\"%.1f\" y1=\"%.1f\" x2=\"%.1f\" y2=\"%.1f\" stroke=\"%s\" stroke-width=\"%.1f\" stroke-linecap=\"round\"/>\n",
				atual.x, atual.y, nx, ny, cor, largura)
			atual.x, atual.y = nx, ny
			segmentos++
		case '+':
			atual.ang += anguloGraus * math.Pi / 180
		case '-':
			atual.ang -= anguloGraus * math.Pi / 180
		case '[':
			pilha = append(pilha, atual)
			profundidade++
		case ']':
			atual = pilha[len(pilha)-1]
			pilha = pilha[:len(pilha)-1]
			profundidade--
		}
	}
	b.WriteString("</svg>\n")
	return Obra{
		Sistema: "lsystem", Nome: nomeSistema("lsystem"), Semente: semente, Paleta: nomePaleta,
		Elementos: segmentos,
		Detalhe: fmt.Sprintf("axioma X, %d iterações, ângulo de %s°, %d símbolos no programa",
			iteracoes, strings.Replace(fmt.Sprintf("%.1f", anguloGraus), ".", ",", 1), len(programa)),
		SVG: b.String(),
	}
}

// --- 3. autômato celular elementar (Regra 30 / 110) ---

// proximaGeracao aplica a regra de Wolfram a uma linha circular.
func proximaGeracao(linha []bool, regra int) []bool {
	n := len(linha)
	prox := make([]bool, n)
	for i := 0; i < n; i++ {
		esq := linha[(i-1+n)%n]
		centro := linha[i]
		dir := linha[(i+1)%n]
		indice := 0
		if esq {
			indice |= 4
		}
		if centro {
			indice |= 2
		}
		if dir {
			indice |= 1
		}
		prox[i] = regra>>indice&1 == 1
	}
	return prox
}

func gerarAutomato(semente uint64, p paleta, nomePaleta string) Obra {
	s := novoSorteio(semente)
	regra := 30
	if semente%2 == 1 {
		regra = 110
	}
	const colunas = 152
	const linhas = 104
	celula := float64(larguraObra) / colunas // 5 px
	linha := make([]bool, colunas)
	linha[colunas/2] = true // uma única célula viva no centro
	// a semente semeia algumas células extras simétricas
	extras := int(s.flutuante() * 6)
	for i := 0; i < extras; i++ {
		pos := int(s.flutuante() * colunas / 2)
		linha[pos] = true
		linha[colunas-1-pos] = true
	}
	b := cabecalhoSVG(p, fmt.Sprintf("Autômato celular Regra %d, semente %d", regra, semente))
	vivas := 0
	for y := 0; y < linhas; y++ {
		cor := p.Cores[y%len(p.Cores)]
		// funde células vivas vizinhas num retângulo só (SVG enxuto)
		inicio := -1
		for x := 0; x <= colunas; x++ {
			viva := x < colunas && linha[x]
			if viva && inicio < 0 {
				inicio = x
			}
			if !viva && inicio >= 0 {
				fmt.Fprintf(b, "<rect x=\"%.0f\" y=\"%.0f\" width=\"%.0f\" height=\"%.0f\" fill=\"%s\"/>\n",
					float64(inicio)*celula, float64(y)*celula, float64(x-inicio)*celula, celula, cor)
				vivas += x - inicio
				inicio = -1
			}
		}
		linha = proximaGeracao(linha, regra)
	}
	b.WriteString("</svg>\n")
	return Obra{
		Sistema: "automato", Nome: nomeSistema("automato"), Semente: semente, Paleta: nomePaleta,
		Elementos: vivas,
		Detalhe:   fmt.Sprintf("Regra %d de Wolfram, %d gerações × %d células, %d células vivas desenhadas", regra, linhas, colunas, vivas),
		SVG:       b.String(),
	}
}

// --- 4. Voronoi por força bruta em grade ---

func gerarVoronoi(semente uint64, p paleta, nomePaleta string) Obra {
	s := novoSorteio(semente)
	const pontos = 26
	type ponto struct{ x, y float64 }
	sementes := make([]ponto, pontos)
	for i := range sementes {
		sementes[i] = ponto{s.intervalo(24, larguraObra-24), s.intervalo(24, alturaObra-24)}
	}
	const gradeX, gradeY = 95, 65
	cw := float64(larguraObra) / gradeX
	ch := float64(alturaObra) / gradeY
	b := cabecalhoSVG(p, fmt.Sprintf("Voronoi, semente %d", semente))
	// cada célula da grade pertence à semente mais próxima (força bruta)
	dono := make([][]int, gradeY)
	for gy := 0; gy < gradeY; gy++ {
		dono[gy] = make([]int, gradeX)
		for gx := 0; gx < gradeX; gx++ {
			cx, cy := (float64(gx)+0.5)*cw, (float64(gy)+0.5)*ch
			melhor, melhorDist := 0, math.MaxFloat64
			for i, pt := range sementes {
				d := (cx-pt.x)*(cx-pt.x) + (cy-pt.y)*(cy-pt.y)
				if d < melhorDist {
					melhor, melhorDist = i, d
				}
			}
			dono[gy][gx] = melhor
		}
	}
	celulas := 0
	for gy := 0; gy < gradeY; gy++ {
		inicio := 0
		for gx := 1; gx <= gradeX; gx++ {
			if gx == gradeX || dono[gy][gx] != dono[gy][inicio] {
				cor := p.Cores[dono[gy][inicio]%len(p.Cores)]
				fmt.Fprintf(b, "<rect x=\"%.1f\" y=\"%.1f\" width=\"%.1f\" height=\"%.1f\" fill=\"%s\" opacity=\"0.88\"/>\n",
					float64(inicio)*cw, float64(gy)*ch, float64(gx-inicio)*cw, ch, cor)
				celulas++
				inicio = gx
			}
		}
	}
	// fronteiras: onde o dono muda, risca a borda da célula
	for gy := 0; gy < gradeY; gy++ {
		for gx := 0; gx < gradeX; gx++ {
			if gx+1 < gradeX && dono[gy][gx] != dono[gy][gx+1] {
				fmt.Fprintf(b, "<line x1=\"%.1f\" y1=\"%.1f\" x2=\"%.1f\" y2=\"%.1f\" stroke=\"%s\" stroke-width=\"1.4\"/>\n",
					float64(gx+1)*cw, float64(gy)*ch, float64(gx+1)*cw, float64(gy+1)*ch, p.Fundo)
			}
			if gy+1 < gradeY && dono[gy][gx] != dono[gy+1][gx] {
				fmt.Fprintf(b, "<line x1=\"%.1f\" y1=\"%.1f\" x2=\"%.1f\" y2=\"%.1f\" stroke=\"%s\" stroke-width=\"1.4\"/>\n",
					float64(gx)*cw, float64(gy+1)*ch, float64(gx+1)*cw, float64(gy+1)*ch, p.Fundo)
			}
		}
	}
	for _, pt := range sementes {
		fmt.Fprintf(b, "<circle cx=\"%.1f\" cy=\"%.1f\" r=\"3.4\" fill=\"%s\" stroke=\"%s\" stroke-width=\"1.2\"/>\n",
			pt.x, pt.y, p.Fundo, p.Cores[2])
	}
	b.WriteString("</svg>\n")
	return Obra{
		Sistema: "voronoi", Nome: nomeSistema("voronoi"), Semente: semente, Paleta: nomePaleta,
		Elementos: pontos,
		Detalhe:   fmt.Sprintf("%d pontos-semente, grade %d×%d por força bruta, %d faixas de células fundidas", pontos, gradeX, gradeY, celulas),
		SVG:       b.String(),
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
