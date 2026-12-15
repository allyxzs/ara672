package main

import (
	_ "embed"
	"fmt"
	"strings"
)

// Demo determinística offline: fontes fictícias de
// exemplo/fontes-exemplo.json embutidas, referência fixa 2026-12-15.

//go:embed exemplo/fontes-exemplo.json
var fontesExemplo []byte

func demoPainel() (*Entrada, *Painel) {
	e, p, err := analisar(fontesExemplo)
	if err != nil {
		panic("fontes de exemplo inválidas: " + err.Error())
	}
	return e, p
}

func rodarDemo() string {
	_, p := demoPainel()
	var b strings.Builder
	b.WriteString("ARA 672 — Dashboard Automático · cockpit de instrumentos\n")
	fmt.Fprintf(&b, "Painel: %s (fontes fictícias locais, referência %s)\n\n", p.Titulo, p.Referencia)
	fmt.Fprintf(&b, "Layout automático: %d fontes → grade %d×%d (%s)\n", p.Fontes, p.Layout.Colunas, p.Layout.Linhas, p.Layout.Regra)
	fmt.Fprintf(&b, "Ordem de destaque: %s\n\n", strings.Join(p.Layout.OrdemDestaque, " › "))
	for _, k := range p.KPIs {
		fmt.Fprintf(&b, "◉ %s [%s · %s · %s]\n", k.Nome, k.Instrumento, k.Tipo, k.Tamanho)
		fmt.Fprintf(&b, "  total %s · média %s · último %s (%s vs primeiro)\n",
			fmtValor(k.Total, k.Unidade), fmtValor(k.Media, k.Unidade),
			fmtValor(k.Ultimo, k.Unidade), fmtPct(k.VariacaoPct))
		fmt.Fprintf(&b, "  melhor %s (%s) · pior %s (%s) · tendência %s/período\n",
			k.MelhorPeriodo, fmtValor(k.MelhorValor, k.Unidade),
			k.PiorPeriodo, fmtValor(k.PiorValor, k.Unidade),
			fmtValor(k.TendenciaPorPeriodo, k.Unidade))
		if k.TemAnterior {
			fmt.Fprintf(&b, "  comparativo: atual %s × anterior %s = %s · ponteiro a %s°\n",
				fmtValor(k.Total, k.Unidade), fmtValor(k.TotalAnterior, k.Unidade),
				fmtPct(k.VariacaoPeriodoPct), fmtNum(k.AnguloPonteiro))
		}
	}
	fmt.Fprintf(&b, "\nMaior alta: %s · maior queda (ou menor alta): %s\n", p.MaiorAlta, p.MaiorQueda)
	b.WriteString("Fontes são arquivos locais seus: nenhuma rede externa foi acessada.\n")
	return b.String()
}
