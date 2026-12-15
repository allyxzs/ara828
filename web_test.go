package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func requisitar(t *testing.T, caminho string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, caminho, nil)
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	rec := requisitar(t, "/api/health")
	if rec.Code != http.StatusOK {
		t.Fatalf("health: status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["agente"] != "ara828" || corpo["ok"] != true {
		t.Errorf("health inesperado: %v", corpo)
	}
}

func TestPaginaDaGaleria(t *testing.T) {
	rec := requisitar(t, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("página: status %d", rec.Code)
	}
	html := rec.Body.String()
	for _, trecho := range []string{"galeria", "plaqueta", "banco", "Mesa do curador"} {
		if !strings.Contains(html, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
}

func TestAPIObra(t *testing.T) {
	rec := requisitar(t, "/api/obra?sistema=voronoi&semente=7&paleta=por-do-sol")
	if rec.Code != http.StatusOK {
		t.Fatalf("obra: status %d", rec.Code)
	}
	var obra Obra
	if err := json.Unmarshal(rec.Body.Bytes(), &obra); err != nil {
		t.Fatal(err)
	}
	if obra.Sistema != "voronoi" || obra.Semente != 7 || obra.Elementos != 26 {
		t.Errorf("obra inesperada: %+v", obra)
	}
	if !strings.HasPrefix(obra.SVG, "<svg") {
		t.Error("obra sem SVG")
	}
}

func TestAPIObraInvalida(t *testing.T) {
	rec := requisitar(t, "/api/obra?sistema=aquarela")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("sistema inválido: status %d, esperava 400", rec.Code)
	}
	rec = requisitar(t, "/nada")
	if rec.Code != http.StatusNotFound {
		t.Errorf("rota desconhecida: status %d, esperava 404", rec.Code)
	}
}

func TestAPIDemo(t *testing.T) {
	rec := requisitar(t, "/api/demo")
	if rec.Code != http.StatusOK {
		t.Fatalf("demo: status %d", rec.Code)
	}
	var corpo struct {
		Obras []struct {
			Titulo    string `json:"titulo"`
			Elementos int    `json:"elementos"`
		} `json:"obras"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if len(corpo.Obras) != 4 || corpo.Obras[0].Titulo != "Correnteza" {
		t.Errorf("demo inesperada: %+v", corpo.Obras)
	}
}
