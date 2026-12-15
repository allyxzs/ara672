package main

import (
	"fmt"
	"html"
	"math"
	"strings"
)

// graficoSVG desenha o painel de instrumentos da demo: medidores
// redondos com ponteiro = variação vs período anterior, horizonte
// artificial com a série principal e barras atual × anterior.
// Determinístico byte a byte (sem relógio, sem aleatório).

func pontoCirculo(cx, cy, r, graus float64) (float64, float64) {
	rad := (graus - 90) * math.Pi / 180
	return cx + r*math.Cos(rad), cy + r*math.Sin(rad)
}

func medidorSVG(b *strings.Builder, cx, cy, r float64, k KPI) {
	fmt.Fprintf(b, `<circle cx="%.0f" cy="%.0f" r="%.0f" fill="#101418" stroke="#3d4750" stroke-width="6"/>`+"\n", cx, cy, r)
	fmt.Fprintf(b, `<circle cx="%.0f" cy="%.0f" r="%.0f" fill="none" stroke="#c8b280" stroke-width="1.5"/>`+"\n", cx, cy, r-8)
	for _, g := range []float64{-120, -60, 0, 60, 120} {
		x1, y1 := pontoCirculo(cx, cy, r-16, g)
		x2, y2 := pontoCirculo(cx, cy, r-26, g)
		fmt.Fprintf(b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#e8e2d0" stroke-width="2.5"/>`+"\n", x1, y1, x2, y2)
	}
	// Arco vermelho (queda) e verde (alta) simplificados como traços curtos.
	for _, g := range []float64{-105, -90, -75} {
		x, y := pontoCirculo(cx, cy, r-21, g)
		fmt.Fprintf(b, `<circle cx="%.1f" cy="%.1f" r="3" fill="#d64541"/>`+"\n", x, y)
	}
	for _, g := range []float64{75, 90, 105} {
		x, y := pontoCirculo(cx, cy, r-21, g)
		fmt.Fprintf(b, `<circle cx="%.1f" cy="%.1f" r="3" fill="#57c46a"/>`+"\n", x, y)
	}
	px, py := pontoCirculo(cx, cy, r-30, k.AnguloPonteiro)
	fmt.Fprintf(b, `<line x1="%.0f" y1="%.0f" x2="%.1f" y2="%.1f" stroke="#f0b429" stroke-width="4" stroke-linecap="round"/>`+"\n", cx, cy, px, py)
	fmt.Fprintf(b, `<circle cx="%.0f" cy="%.0f" r="7" fill="#22282e" stroke="#c8b280" stroke-width="2"/>`+"\n", cx, cy)
	fmt.Fprintf(b, `<text x="%.0f" y="%.0f" text-anchor="middle" font-family="monospace" font-size="15" font-weight="bold" fill="#f0b429">%s</text>`+"\n",
		cx, cy+r*0.52, html.EscapeString(fmtPct(varDestaque(k))))
	fmt.Fprintf(b, `<rect x="%.0f" y="%.0f" width="150" height="30" rx="3" fill="#1c2126" stroke="#c8b280"/>`+"\n", cx-75, cy+r+12)
	fmt.Fprintf(b, `<text x="%.0f" y="%.0f" text-anchor="middle" font-family="monospace" font-size="12" fill="#e8e2d0">%s</text>`+"\n",
		cx, cy+r+25, html.EscapeString(strings.ToUpper(k.Nome)))
	fmt.Fprintf(b, `<text x="%.0f" y="%.0f" text-anchor="middle" font-family="monospace" font-size="10" fill="#9aa5ad">%s · total %s</text>`+"\n",
		cx, cy+r+38, html.EscapeString(k.Instrumento), html.EscapeString(fmtValor(k.Total, k.Unidade)))
}

func graficoSVG() string {
	e, p := demoPainel()
	const largura, altura = 960, 560
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="Cockpit do painel %s">`+"\n",
		largura, altura, largura, altura, html.EscapeString(p.Titulo))
	b.WriteString(`<rect width="960" height="560" fill="#171c20"/>` + "\n")
	b.WriteString(`<rect x="12" y="12" width="936" height="536" rx="18" fill="#20262c" stroke="#3d4750" stroke-width="3"/>` + "\n")
	// Rebites do painel.
	for x := 36; x <= 924; x += 74 {
		fmt.Fprintf(&b, `<circle cx="%d" cy="30" r="4" fill="#454f57" stroke="#101418"/>`+"\n", x)
		fmt.Fprintf(&b, `<circle cx="%d" cy="530" r="4" fill="#454f57" stroke="#101418"/>`+"\n", x)
	}
	fmt.Fprintf(&b, `<text x="480" y="66" text-anchor="middle" font-family="Georgia,serif" font-size="25" fill="#e8e2d0">ARA 672 — %s</text>`+"\n", html.EscapeString(p.Titulo))
	fmt.Fprintf(&b, `<text x="480" y="90" text-anchor="middle" font-family="monospace" font-size="13" fill="#9aa5ad">ponteiro = variação vs período anterior · layout automático %d×%d · referência %s</text>`+"\n",
		p.Layout.Colunas, p.Layout.Linhas, html.EscapeString(p.Referencia))
	// Medidores (até 4 na fileira principal do gráfico).
	n := len(p.KPIs)
	if n > 4 {
		n = 4
	}
	for i := 0; i < n; i++ {
		cx := 140 + float64(i)*(680/float64(maxInt(n-1, 1)))
		if n == 1 {
			cx = 480
		}
		medidorSVG(&b, cx, 205, 82, p.KPIs[i])
	}
	// Horizonte artificial: primeira série (atual cheia, anterior tracejada).
	f := e.Fontes[0]
	hx, hy, hw, hh := 70.0, 380.0, 500.0, 120.0
	fmt.Fprintf(&b, `<rect x="%.0f" y="%.0f" width="%.0f" height="%.0f" rx="60" fill="#2e5f7a" stroke="#3d4750" stroke-width="5"/>`+"\n", hx, hy, hw, hh)
	fmt.Fprintf(&b, `<path d="M %.0f %.0f L %.0f %.0f L %.0f %.0f L %.0f %.0f Z" fill="#6b4a2b"/>`+"\n",
		hx+8, hy+hh*0.62, hx+hw-8, hy+hh*0.40, hx+hw-8, hy+hh-8, hx+8, hy+hh-8)
	linha := func(valores []float64) string {
		minV, maxV := valores[0], valores[0]
		for _, v := range append(append([]float64{}, f.Valores...), f.Anterior...) {
			minV, maxV = math.Min(minV, v), math.Max(maxV, v)
		}
		pts := make([]string, len(valores))
		for i, v := range valores {
			x := hx + 36 + float64(i)*(hw-72)/float64(len(valores)-1)
			y := hy + hh - 18 - (v-minV)/(maxV-minV)*(hh-36)
			pts[i] = fmt.Sprintf("%.1f,%.1f", x, y)
		}
		return strings.Join(pts, " ")
	}
	if len(f.Anterior) > 0 {
		fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="#e8e2d0" stroke-width="2" stroke-dasharray="6 5"/>`+"\n", linha(f.Anterior))
	}
	fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="#f0b429" stroke-width="3.5"/>`+"\n", linha(f.Valores))
	fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-family="monospace" font-size="12" fill="#e8e2d0">HORIZONTE · %s (— atual · - - anterior)</text>`+"\n",
		hx+16, hy+24, html.EscapeString(f.Nome))
	// Barras comparativas à direita.
	bx := 620.0
	fmt.Fprintf(&b, `<text x="%.0f" y="404" font-family="monospace" font-size="12" fill="#e8e2d0">ATUAL × ANTERIOR (variação)</text>`+"\n", bx)
	for i, k := range p.KPIs {
		y := 424 + float64(i)*22
		v := varDestaque(k)
		larg := math.Min(math.Abs(v), 40) / 40 * 150
		cor, x0 := "#57c46a", bx+110
		if v < 0 {
			cor, x0 = "#d64541", bx+110-larg
		}
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-family="monospace" font-size="11" fill="#9aa5ad">%s</text>`+"\n", bx, y+4, html.EscapeString(k.Nome))
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.0f" width="%.1f" height="12" fill="%s"/>`+"\n", x0, y-8, larg, cor)
		fmt.Fprintf(&b, `<line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#e8e2d0"/>`+"\n", bx+110, y-10, bx+110, y+8)
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-family="monospace" font-size="11" fill="#e8e2d0">%s</text>`+"\n", bx+270, y+4, html.EscapeString(fmtPct(v)))
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
