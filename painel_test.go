package main

import (
	"strings"
	"testing"
)

func TestDemoKPIsConferidos(t *testing.T) {
	_, p := demoPainel()
	if p.Fontes != 4 || p.Layout.Colunas != 2 || p.Layout.Linhas != 2 {
		t.Fatalf("layout = %+v", p.Layout)
	}
	v := p.KPIs[0]
	// Vendas: 82+88+91+104+126+141=632; anterior 511; 632/511-1=23,68%
	if v.Nome != "Vendas" || v.Total != 632 || v.Media != 105.33 || v.TotalAnterior != 511 {
		t.Fatalf("vendas = %+v", v)
	}
	if v.VariacaoPeriodoPct != 23.68 || v.VariacaoPct != 71.95 {
		t.Fatalf("variações vendas = %v / %v", v.VariacaoPeriodoPct, v.VariacaoPct)
	}
	if v.MelhorPeriodo != "dez" || v.PiorPeriodo != "jul" || v.Tamanho != "destaque" {
		t.Fatalf("extremos vendas = %+v", v)
	}
	if v.Instrumento != "horizonte artificial" || p.KPIs[1].Instrumento != "altímetro" || p.KPIs[2].Instrumento != "velocímetro" {
		t.Fatalf("instrumentos = %s %s %s", v.Instrumento, p.KPIs[1].Instrumento, p.KPIs[2].Instrumento)
	}
	if !strings.HasPrefix(p.MaiorAlta, "Vendas") {
		t.Fatalf("maior alta = %q", p.MaiorAlta)
	}
}

func TestLayoutAutomatico(t *testing.T) {
	casos := map[int]int{1: 1, 2: 2, 3: 2, 4: 2, 5: 3, 9: 3, 10: 4, 12: 4}
	for n, esperado := range casos {
		if c, _ := layoutPara(n); c != esperado {
			t.Fatalf("layoutPara(%d) = %d, esperado %d", n, c, esperado)
		}
	}
}

func TestAnguloPonteiroComTrava(t *testing.T) {
	if anguloPonteiro(0) != 0 || anguloPonteiro(25) != 60 || anguloPonteiro(-25) != -60 {
		t.Fatal("ângulos básicos errados")
	}
	if anguloPonteiro(500) != 120 || anguloPonteiro(-500) != -120 {
		t.Fatal("trava do ponteiro falhou")
	}
}

func TestSemAnteriorUsaUltimoVsPrimeiro(t *testing.T) {
	_, p, err := analisar([]byte(`{"fontes":[{"nome":"X","valores":[100,110,121]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	k := p.KPIs[0]
	if k.TemAnterior || k.VariacaoPct != 21 || k.AnguloPonteiro != 50.4 {
		t.Fatalf("kpi = %+v", k)
	}
	if k.MelhorPeriodo != "P3" || k.PiorPeriodo != "P1" {
		t.Fatalf("períodos automáticos = %+v", k)
	}
}

func TestTendencia(t *testing.T) {
	if inclinacao([]float64{1, 2, 3, 4}) != 1 {
		t.Fatal("inclinação de reta unitária != 1")
	}
	if inclinacao([]float64{4, 3, 2, 1}) != -1 {
		t.Fatal("inclinação de reta descendente != -1")
	}
}

func TestValidacoes(t *testing.T) {
	ruins := []string{
		`{"fontes":[]}`,
		`{"fontes":[{"nome":"","valores":[1,2]}]}`,
		`{"fontes":[{"nome":"A","valores":[1]}]}`,
		`{"fontes":[{"nome":"A","tipo":"pizza","valores":[1,2]}]}`,
		`{"fontes":[{"nome":"A","valores":[1,2],"periodos":["jan"]}]}`,
		`{"fontes":[{"nome":"A","valores":[1,2],"anterior":[1]}]}`,
		`{"fontes":[{"nome":"A","valores":[1,2]},{"nome":"A","valores":[3,4]}]}`,
		`{"fontes":[{"nome":"A","valores":[1,2],"campo_extra":1}]}`,
		`não é json`,
	}
	for _, js := range ruins {
		if _, _, err := analisar([]byte(js)); err == nil {
			t.Fatalf("aceitou entrada inválida: %s", js)
		}
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	if rodarDemo() != rodarDemo() {
		t.Fatal("demo não determinística")
	}
	for _, trecho := range []string{"ARA 672", "632 R$ mil", "+23,68%", "2026-12-15", "nenhuma rede externa"} {
		if !strings.Contains(rodarDemo(), trecho) {
			t.Fatalf("demo sem %q", trecho)
		}
	}
	g := graficoSVG()
	if g != graficoSVG() {
		t.Fatal("gráfico não determinístico")
	}
	for _, trecho := range []string{"<svg", "VENDAS", "HORIZONTE", "ATUAL × ANTERIOR"} {
		if !strings.Contains(g, trecho) {
			t.Fatalf("gráfico sem %q", trecho)
		}
	}
}

func TestFormatacaoPtBR(t *testing.T) {
	if fmtNum(1234.5) != "1.234,5" || fmtNum(-0.25) != "-0,25" || fmtPct(23.68) != "+23,68%" || fmtPct(-3) != "-3%" {
		t.Fatalf("formatação: %s %s %s", fmtNum(1234.5), fmtPct(23.68), fmtPct(-3))
	}
	if fmtValor(3.8, "%") != "3,8%" || fmtValor(632, "R$ mil") != "632 R$ mil" {
		t.Fatal("fmtValor errado")
	}
}
