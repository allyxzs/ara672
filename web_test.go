package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func requisitar(t *testing.T, metodo, rota, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, rota, strings.NewReader(corpo))
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestHealthExato(t *testing.T) {
	rec := requisitar(t, http.MethodGet, "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("health = %d", rec.Code)
	}
	var h map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &h); err != nil {
		t.Fatal(err)
	}
	if h["ok"] != true || h["agente"] != "ara672" || h["porta"] != float64(6720) {
		t.Fatalf("health = %v", h)
	}
}

func TestAPIDemoEMontar(t *testing.T) {
	rec := requisitar(t, http.MethodGet, "/api/demo", "")
	var p Painel
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &p) != nil || p.Fontes != 4 {
		t.Fatalf("demo = %d %s", rec.Code, rec.Body.String())
	}
	rec = requisitar(t, http.MethodPost, "/api/montar",
		`{"titulo":"Mini","fontes":[{"nome":"Cliques","tipo":"contador","valores":[10,20],"anterior":[10,10]}]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("montar = %d %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if p.KPIs[0].Total != 30 || p.KPIs[0].VariacaoPeriodoPct != 50 || p.Layout.Colunas != 1 {
		t.Fatalf("montar = %+v", p)
	}
	rec = requisitar(t, http.MethodPost, "/api/montar", `{"fontes":[]}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("montar inválido = %d", rec.Code)
	}
	rec = requisitar(t, http.MethodGet, "/api/montar", "")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET montar = %d", rec.Code)
	}
	rec = requisitar(t, http.MethodGet, "/nada", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("rota desconhecida = %d", rec.Code)
	}
}

func TestPaginaCockpit(t *testing.T) {
	rec := requisitar(t, http.MethodGet, "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d", rec.Code)
	}
	corpo := rec.Body.String()
	for _, trecho := range []string{
		"ARA 672", "cockpit", "HORIZONTE ARTIFICIAL", "VENDAS", "PEDIDOS",
		"plaqueta", "interruptor", "/api/montar", "127.0.0.1:6720",
		"fontes são", "arquivos locais seus",
	} {
		if !strings.Contains(corpo, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
	if strings.Contains(corpo, "http://") && !strings.Contains(corpo, "127.0.0.1") {
		t.Fatal("página referencia rede externa")
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("sem Cache-Control: no-store")
	}
}
