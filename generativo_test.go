package main

import (
	"strings"
	"testing"
)

func TestQuatroSistemasGeramSVG(t *testing.T) {
	for _, sistema := range sistemas {
		obra, err := Gerar(sistema, 828, "oceano")
		if err != nil {
			t.Fatalf("%s: %v", sistema, err)
		}
		if !strings.HasPrefix(obra.SVG, "<svg") || !strings.HasSuffix(obra.SVG, "</svg>\n") {
			t.Errorf("%s: SVG malformado", sistema)
		}
		if obra.Elementos <= 0 {
			t.Errorf("%s: nenhum elemento desenhado", sistema)
		}
	}
}

func TestDeterminismoPorSemente(t *testing.T) {
	for _, sistema := range sistemas {
		a, _ := Gerar(sistema, 123, "floresta")
		b, _ := Gerar(sistema, 123, "floresta")
		c, _ := Gerar(sistema, 124, "floresta")
		if a.SVG != b.SVG {
			t.Errorf("%s: mesma semente gerou obras diferentes", sistema)
		}
		if a.SVG == c.SVG {
			t.Errorf("%s: sementes diferentes geraram a mesma obra", sistema)
		}
	}
}

func TestSistemaEPaletaDesconhecidos(t *testing.T) {
	if _, err := Gerar("aquarela", 1, "oceano"); err == nil {
		t.Error("sistema desconhecido deveria dar erro")
	}
	if _, err := Gerar("fluxo", 1, "neon"); err == nil {
		t.Error("paleta desconhecida deveria dar erro")
	}
}

func TestFluxoTem220Particulas(t *testing.T) {
	obra, _ := Gerar("fluxo", 828, "oceano")
	if obra.Elementos != 220 {
		t.Errorf("esperava 220 partículas, veio %d", obra.Elementos)
	}
	if n := strings.Count(obra.SVG, "<polyline"); n != 220 {
		t.Errorf("esperava 220 polylines, veio %d", n)
	}
}

func TestLSystemExpandeEGeraSegmentos(t *testing.T) {
	programa := expandirLSystem("X", map[rune]string{'X': "F+[[X]-X]-F[-FX]+X", 'F': "FF"}, 5)
	if len(programa) < 1000 {
		t.Errorf("programa curto demais: %d símbolos", len(programa))
	}
	obra, _ := Gerar("lsystem", 42, "floresta")
	if obra.Elementos < 500 {
		t.Errorf("planta com poucos segmentos: %d", obra.Elementos)
	}
	if n := strings.Count(obra.SVG, "<line"); n != obra.Elementos {
		t.Errorf("segmentos %d != linhas no SVG %d", obra.Elementos, n)
	}
}

func TestAutomatoRegras30e110(t *testing.T) {
	// Regra 30: uma célula viva gera três na geração seguinte
	linha := []bool{false, false, true, false, false}
	prox := proximaGeracao(linha, 30)
	vivas := 0
	for _, v := range prox {
		if v {
			vivas++
		}
	}
	if vivas != 3 {
		t.Errorf("Regra 30: esperava 3 vivas, veio %d (%v)", vivas, prox)
	}
	// Regra 110 também é conhecida por crescer a partir de uma célula
	prox110 := proximaGeracao(linha, 110)
	vivas = 0
	for _, v := range prox110 {
		if v {
			vivas++
		}
	}
	if vivas != 2 {
		t.Errorf("Regra 110: esperava 2 vivas, veio %d (%v)", vivas, prox110)
	}
	par, _ := Gerar("automato", 30, "tinta")
	impar, _ := Gerar("automato", 31, "tinta")
	if !strings.Contains(par.Detalhe, "Regra 30") || !strings.Contains(impar.Detalhe, "Regra 110") {
		t.Errorf("semente par=30, ímpar=110: %q / %q", par.Detalhe, impar.Detalhe)
	}
}

func TestVoronoiTem26Pontos(t *testing.T) {
	obra, _ := Gerar("voronoi", 7, "por-do-sol")
	if obra.Elementos != 26 {
		t.Errorf("esperava 26 pontos-semente, veio %d", obra.Elementos)
	}
	if n := strings.Count(obra.SVG, "<circle"); n != 26 {
		t.Errorf("esperava 26 círculos de semente, veio %d", n)
	}
}

func TestDemoFixa(t *testing.T) {
	obras := obrasDemo()
	if len(obras) != 4 {
		t.Fatalf("demo deveria ter 4 obras, tem %d", len(obras))
	}
	rel := relatorioDemo()
	for _, trecho := range []string{"Correnteza", "Samambaia de inverno", "Regra trinta", "Territórios do entardecer", "semente 828"} {
		if !strings.Contains(rel, trecho) {
			t.Errorf("relatório da demo sem %q", trecho)
		}
	}
	if relatorioDemo() != rel {
		t.Error("demo não é determinística")
	}
}

func TestGraficoEmolduradoDeterministico(t *testing.T) {
	a, b := graficoSVG(), graficoSVG()
	if a != b {
		t.Error("grafico.svg não é determinístico")
	}
	if !strings.Contains(a, "Correnteza") || !strings.Contains(a, "<polyline") {
		t.Error("grafico deveria emoldurar a obra de fluxo da demo")
	}
}
