package main

import (
	"fmt"
	"strings"
)

// A exposição fixa da demonstração: uma obra de cada sistema, com
// sementes e paletas fixas — os mesmos valores em qualquer máquina.
type obraDemo struct {
	sistema string
	semente uint64
	paleta  string
	titulo  string
}

var exposicaoDemo = []obraDemo{
	{"fluxo", 828, "oceano", "Correnteza"},
	{"lsystem", 42, "floresta", "Samambaia de inverno"},
	{"automato", 30, "tinta", "Regra trinta"},
	{"voronoi", 7, "por-do-sol", "Territórios do entardecer"},
}

func obrasDemo() []Obra {
	obras := make([]Obra, 0, len(exposicaoDemo))
	for _, d := range exposicaoDemo {
		obra, err := Gerar(d.sistema, d.semente, d.paleta)
		if err != nil {
			panic(err) // exposição fixa: nunca acontece
		}
		obras = append(obras, obra)
	}
	return obras
}

func relatorioDemo() string {
	var b strings.Builder
	b.WriteString("ARA 828 · Arte Generativa — exposição de demonstração\n")
	b.WriteString("Quatro sistemas, quatro sementes fixas — a mesma arte em qualquer máquina:\n")
	total := 0
	for i, obra := range obrasDemo() {
		d := exposicaoDemo[i]
		fmt.Fprintf(&b, "[%d] \"%s\" — %s · semente %d · paleta %s\n", i+1, d.titulo, obra.Nome, obra.Semente, paletas[d.paleta].Nome)
		fmt.Fprintf(&b, "    %d elementos · %s\n", obra.Elementos, obra.Detalhe)
		total += obra.Elementos
	}
	fmt.Fprintf(&b, "Total: %d elementos desenhados pelos quatro sistemas\n", total)
	b.WriteString("Troque a semente e a obra muda; repita a semente e ela volta idêntica, byte a byte.\n")
	return b.String()
}
