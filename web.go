package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

const portaPadrao = 8280

func novoMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", paginaInicial)
	mux.HandleFunc("/api/health", apiHealth)
	mux.HandleFunc("/api/demo", apiDemo)
	mux.HandleFunc("/api/obra", apiObra)
	return mux
}

func servir(porta int) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", porta),
		Handler:           novoMux(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	return srv.ListenAndServe()
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func paginaInicial(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		escreverJSON(w, http.StatusNotFound, map[string]string{"erro": "rota não encontrada"})
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, paginaGaleria)
}

func apiHealth(w http.ResponseWriter, r *http.Request) {
	escreverJSON(w, http.StatusOK, map[string]any{
		"ok": true, "agente": "ara828", "nome": "Arte Generativa", "porta": portaPadrao,
	})
}

func apiDemo(w http.ResponseWriter, r *http.Request) {
	type item struct {
		Titulo string `json:"titulo"`
		Obra
	}
	itens := make([]item, 0, len(exposicaoDemo))
	for i, obra := range obrasDemo() {
		obra.SVG = "" // a demo lista estatísticas; a arte vem de /api/obra
		itens = append(itens, item{Titulo: exposicaoDemo[i].titulo, Obra: obra})
	}
	escreverJSON(w, http.StatusOK, map[string]any{"obras": itens})
}

// GET /api/obra?sistema=fluxo&semente=828&paleta=oceano
func apiObra(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	sistema := q.Get("sistema")
	if sistema == "" {
		sistema = "fluxo"
	}
	semente, _ := strconv.ParseUint(q.Get("semente"), 10, 64)
	if q.Get("semente") == "" {
		semente = 828
	}
	paleta := q.Get("paleta")
	if paleta == "" {
		paleta = "oceano"
	}
	obra, err := Gerar(sistema, semente, paleta)
	if err != nil {
		escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
		return
	}
	escreverJSON(w, http.StatusOK, obra)
}
