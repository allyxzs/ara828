// CLI do ARA 828 · Arte Generativa: demo, gerar, grafico, serve.
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const ajuda = `ARA 828 · Arte Generativa — sistemas que criam arte ao vivo
Quatro sistemas determinísticos por semente gerando SVG, 100% local.

Uso:
  ara828 demo                          exposição de demonstração fixa
  ara828 gerar [opções]                gera uma obra em SVG
  ara828 grafico [caminho]             obra demo emoldurada (padrão: assets/grafico.svg)
  ara828 serve [porta]                 galeria web em http://127.0.0.1:8280/
  ara828 help                          esta ajuda
  ara828 --version                     versão

Opções de gerar:
  --sistema S    fluxo | lsystem | automato | voronoi (padrão: fluxo)
  --semente N    semente do sistema (padrão: 828)
  --paleta P     oceano | por-do-sol | floresta | tinta (padrão: oceano)
  --saida ARQ    grava o SVG neste arquivo (padrão: imprime na tela)

Exemplos:
  ara828 gerar --sistema fluxo --semente 828 --saida correnteza.svg
  ara828 gerar --sistema lsystem --semente 42 --paleta floresta --saida planta.svg
  ara828 gerar --sistema automato --semente 31 --paleta tinta --saida regra110.svg
  ara828 gerar --sistema voronoi --semente 7 --paleta por-do-sol --saida territorios.svg

Mesma semente, mesma obra — byte a byte, em qualquer máquina.
Nada sai do seu computador: o servidor escuta só em 127.0.0.1 e não há
rede, contas nem telemetria. Go só com a biblioteca padrão.`

func main() {
	args := os.Args[1:]
	comando := "help"
	if len(args) > 0 {
		comando = args[0]
	}
	switch comando {
	case "demo":
		fmt.Print(relatorioDemo())
	case "gerar":
		if err := gerarCLI(args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	case "grafico":
		caminho := "assets/grafico.svg"
		if len(args) > 1 {
			caminho = args[1]
		}
		if err := os.WriteFile(caminho, []byte(graficoSVG()), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "não consegui gravar %s: %v\n", caminho, err)
			os.Exit(2)
		}
		fmt.Printf("gráfico gravado em %s\n", caminho)
	case "serve":
		porta := portaPadrao
		if len(args) > 1 {
			if p, err := strconv.Atoi(args[1]); err == nil {
				porta = p
			}
		}
		fmt.Printf("ARA 828 · Arte Generativa — galeria em http://127.0.0.1:%d/ (Ctrl+C para parar)\n", porta)
		if err := servir(porta); err != nil {
			fmt.Fprintf(os.Stderr, "não consegui subir o servidor: %v\n", err)
			os.Exit(2)
		}
	case "--version", "version":
		fmt.Println("ara828 1.0.0")
	case "help", "--help", "-h":
		fmt.Println(ajuda)
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s\n", comando, ajuda)
		os.Exit(2)
	}
}

func gerarCLI(args []string) error {
	fs := flag.NewFlagSet("gerar", flag.ContinueOnError)
	sistema := fs.String("sistema", "fluxo", "fluxo|lsystem|automato|voronoi")
	semente := fs.Uint64("semente", 828, "semente do sistema")
	paleta := fs.String("paleta", "oceano", strings.Join(nomesPaletas, "|"))
	saida := fs.String("saida", "", "arquivo SVG de saída")
	if err := fs.Parse(args); err != nil {
		return err
	}
	obra, err := Gerar(*sistema, *semente, *paleta)
	if err != nil {
		return err
	}
	if *saida == "" {
		fmt.Print(obra.SVG)
		fmt.Fprintf(os.Stderr, "%s · semente %d · %d elementos · %s\n",
			obra.Nome, obra.Semente, obra.Elementos, obra.Detalhe)
		return nil
	}
	if err := os.WriteFile(*saida, []byte(obra.SVG), 0o644); err != nil {
		return fmt.Errorf("não consegui gravar %s: %w", *saida, err)
	}
	fmt.Printf("\"%s\" gravada em %s — %d elementos · %s\n",
		obra.Nome, *saida, obra.Elementos, obra.Detalhe)
	return nil
}
