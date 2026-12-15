package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

// Núcleo do Dashboard Automático: lê fontes de dados LOCAIS (JSON do
// usuário), calcula KPIs por fonte, comparativo atual × anterior e
// decide sozinho o layout dos painéis (colunas, instrumento e tamanho
// de cada cartão conforme nº e tipo de fonte). Sem rede externa.

type Fonte struct {
	Nome     string    `json:"nome"`
	Unidade  string    `json:"unidade,omitempty"`
	Tipo     string    `json:"tipo,omitempty"` // serie | contador | taxa
	Periodos []string  `json:"periodos,omitempty"`
	Valores  []float64 `json:"valores"`
	Anterior []float64 `json:"anterior,omitempty"`
}

type Entrada struct {
	Titulo     string  `json:"titulo,omitempty"`
	Referencia string  `json:"referencia,omitempty"`
	Descricao  string  `json:"descricao,omitempty"`
	Fontes     []Fonte `json:"fontes"`
}

type KPI struct {
	Nome                string  `json:"nome"`
	Unidade             string  `json:"unidade,omitempty"`
	Tipo                string  `json:"tipo"`
	Instrumento         string  `json:"instrumento"`
	Tamanho             string  `json:"tamanho"` // normal | destaque
	Periodos            int     `json:"periodos"`
	Total               float64 `json:"total"`
	Media               float64 `json:"media"`
	Primeiro            float64 `json:"primeiro"`
	Ultimo              float64 `json:"ultimo"`
	VariacaoPct         float64 `json:"variacao_pct"` // último × primeiro
	MelhorPeriodo       string  `json:"melhor_periodo"`
	MelhorValor         float64 `json:"melhor_valor"`
	PiorPeriodo         string  `json:"pior_periodo"`
	PiorValor           float64 `json:"pior_valor"`
	TendenciaPorPeriodo float64 `json:"tendencia_por_periodo"` // inclinação (mín. quadrados)
	TemAnterior         bool    `json:"tem_anterior"`
	TotalAnterior       float64 `json:"total_anterior,omitempty"`
	VariacaoPeriodoPct  float64 `json:"variacao_periodo_pct,omitempty"` // total atual × anterior
	AnguloPonteiro      float64 `json:"angulo_ponteiro_graus"`          // -120..120 p/ o medidor
}

type Layout struct {
	Colunas       int      `json:"colunas"`
	Linhas        int      `json:"linhas"`
	OrdemDestaque []string `json:"ordem_destaque"` // por |variação| desc
	Regra         string   `json:"regra"`
}

type Painel struct {
	Titulo     string `json:"titulo"`
	Referencia string `json:"referencia,omitempty"`
	Fontes     int    `json:"fontes"`
	Layout     Layout `json:"layout"`
	KPIs       []KPI  `json:"kpis"`
	MaiorAlta  string `json:"maior_alta"`
	MaiorQueda string `json:"maior_queda"`
	Nota       string `json:"nota"`
}

func arred(v float64) float64 { return math.Round(v*100) / 100 }

func instrumentoDe(tipo string) string {
	switch tipo {
	case "contador":
		return "altímetro"
	case "taxa":
		return "velocímetro"
	default:
		return "horizonte artificial"
	}
}

// anguloPonteiro mapeia variação % (-50..+50, com trava) p/ -120..120°.
func anguloPonteiro(variacaoPct float64) float64 {
	v := math.Max(-50, math.Min(50, variacaoPct))
	return arred(v / 50 * 120)
}

func layoutPara(n int) (colunas int, regra string) {
	switch {
	case n <= 1:
		return 1, "1 fonte: painel único em tela cheia"
	case n == 2:
		return 2, "2 fontes: dois instrumentos lado a lado"
	case n <= 4:
		return 2, "3–4 fontes: grade 2 colunas de instrumentos"
	case n <= 9:
		return 3, "5–9 fontes: grade 3 colunas de instrumentos"
	default:
		return 4, "10+ fontes: grade 4 colunas de instrumentos"
	}
}

func analisar(dados []byte) (*Entrada, *Painel, error) {
	dec := json.NewDecoder(bytes.NewReader(dados))
	dec.DisallowUnknownFields()
	var e Entrada
	if err := dec.Decode(&e); err != nil {
		return nil, nil, fmt.Errorf("JSON inválido: %w", err)
	}
	if len(e.Fontes) == 0 {
		return nil, nil, fmt.Errorf("informe ao menos uma fonte em \"fontes\"")
	}
	if len(e.Fontes) > 12 {
		return nil, nil, fmt.Errorf("máximo de 12 fontes por painel (vieram %d)", len(e.Fontes))
	}
	if strings.TrimSpace(e.Titulo) == "" {
		e.Titulo = "Painel sem título"
	}
	vistos := map[string]bool{}
	p := &Painel{Titulo: e.Titulo, Referencia: e.Referencia, Fontes: len(e.Fontes),
		Nota: "fontes são arquivos locais do usuário; nenhuma rede externa é acessada"}
	for i := range e.Fontes {
		f := &e.Fontes[i]
		f.Nome = strings.TrimSpace(f.Nome)
		if f.Nome == "" {
			return nil, nil, fmt.Errorf("fonte %d sem nome", i+1)
		}
		if vistos[f.Nome] {
			return nil, nil, fmt.Errorf("fonte repetida: %q", f.Nome)
		}
		vistos[f.Nome] = true
		if f.Tipo == "" {
			f.Tipo = "serie"
		}
		if f.Tipo != "serie" && f.Tipo != "contador" && f.Tipo != "taxa" {
			return nil, nil, fmt.Errorf("fonte %q: tipo %q desconhecido (use serie, contador ou taxa)", f.Nome, f.Tipo)
		}
		if len(f.Valores) < 2 || len(f.Valores) > 36 {
			return nil, nil, fmt.Errorf("fonte %q: valores precisa de 2 a 36 pontos (vieram %d)", f.Nome, len(f.Valores))
		}
		for _, v := range f.Valores {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return nil, nil, fmt.Errorf("fonte %q: valor não finito", f.Nome)
			}
		}
		if len(f.Periodos) == 0 {
			for j := range f.Valores {
				f.Periodos = append(f.Periodos, fmt.Sprintf("P%d", j+1))
			}
		}
		if len(f.Periodos) != len(f.Valores) {
			return nil, nil, fmt.Errorf("fonte %q: periodos (%d) e valores (%d) têm tamanhos diferentes", f.Nome, len(f.Periodos), len(f.Valores))
		}
		if len(f.Anterior) != 0 && len(f.Anterior) != len(f.Valores) {
			return nil, nil, fmt.Errorf("fonte %q: anterior (%d) deve ter o mesmo tamanho de valores (%d)", f.Nome, len(f.Anterior), len(f.Valores))
		}
		p.KPIs = append(p.KPIs, calcularKPI(*f))
	}
	colunas, regra := layoutPara(len(e.Fontes))
	ordem := append([]KPI{}, p.KPIs...)
	sort.SliceStable(ordem, func(a, b int) bool {
		va, vb := math.Abs(varDestaque(ordem[a])), math.Abs(varDestaque(ordem[b]))
		if va != vb {
			return va > vb
		}
		return ordem[a].Nome < ordem[b].Nome
	})
	nomes := make([]string, len(ordem))
	for i, k := range ordem {
		nomes[i] = k.Nome
	}
	p.Layout = Layout{Colunas: colunas, Linhas: (len(e.Fontes) + colunas - 1) / colunas,
		OrdemDestaque: nomes, Regra: regra}
	alta, queda := p.KPIs[0], p.KPIs[0]
	for _, k := range p.KPIs[1:] {
		if varDestaque(k) > varDestaque(alta) {
			alta = k
		}
		if varDestaque(k) < varDestaque(queda) {
			queda = k
		}
	}
	p.MaiorAlta = fmt.Sprintf("%s (%s)", alta.Nome, fmtPct(varDestaque(alta)))
	p.MaiorQueda = fmt.Sprintf("%s (%s)", queda.Nome, fmtPct(varDestaque(queda)))
	return &e, p, nil
}

// varDestaque é a variação que manda no ponteiro/destaque: comparativo
// com o período anterior quando existe; senão último × primeiro.
func varDestaque(k KPI) float64 {
	if k.TemAnterior {
		return k.VariacaoPeriodoPct
	}
	return k.VariacaoPct
}

func calcularKPI(f Fonte) KPI {
	n := len(f.Valores)
	total, melhor, pior := 0.0, 0, 0
	for i, v := range f.Valores {
		total += v
		if v > f.Valores[melhor] {
			melhor = i
		}
		if v < f.Valores[pior] {
			pior = i
		}
	}
	k := KPI{Nome: f.Nome, Unidade: f.Unidade, Tipo: f.Tipo,
		Instrumento: instrumentoDe(f.Tipo), Periodos: n,
		Total: arred(total), Media: arred(total / float64(n)),
		Primeiro: f.Valores[0], Ultimo: f.Valores[n-1],
		MelhorPeriodo: f.Periodos[melhor], MelhorValor: f.Valores[melhor],
		PiorPeriodo: f.Periodos[pior], PiorValor: f.Valores[pior],
		TendenciaPorPeriodo: arred(inclinacao(f.Valores))}
	if f.Valores[0] != 0 {
		k.VariacaoPct = arred((f.Valores[n-1] - f.Valores[0]) / math.Abs(f.Valores[0]) * 100)
	}
	if len(f.Anterior) > 0 {
		totAnt := 0.0
		for _, v := range f.Anterior {
			totAnt += v
		}
		k.TemAnterior = true
		k.TotalAnterior = arred(totAnt)
		if totAnt != 0 {
			k.VariacaoPeriodoPct = arred((total - totAnt) / math.Abs(totAnt) * 100)
		}
	}
	k.AnguloPonteiro = anguloPonteiro(varDestaque(k))
	if math.Abs(varDestaque(k)) >= 20 {
		k.Tamanho = "destaque"
	} else {
		k.Tamanho = "normal"
	}
	return k
}

// inclinacao: mínimos quadrados sobre x=0..n-1.
func inclinacao(valores []float64) float64 {
	n := float64(len(valores))
	var sx, sy, sxy, sxx float64
	for i, v := range valores {
		x := float64(i)
		sx += x
		sy += v
		sxy += x * v
		sxx += x * x
	}
	den := n*sxx - sx*sx
	if den == 0 {
		return 0
	}
	return (n*sxy - sx*sy) / den
}

// fmtNum formata em pt-BR: 1.234,56 (sem zeros à toa).
func fmtNum(v float64) string {
	s := fmt.Sprintf("%.2f", v)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	inteiro, frac := s, ""
	if i := strings.Index(s, "."); i >= 0 {
		inteiro, frac = s[:i], s[i+1:]
	}
	var b strings.Builder
	for i, c := range inteiro {
		if i > 0 && (len(inteiro)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	out := b.String()
	if frac != "" {
		out += "," + frac
	}
	if neg {
		out = "-" + out
	}
	return out
}

func fmtPct(v float64) string {
	sinal := "+"
	if v < 0 {
		sinal = ""
	}
	return sinal + fmtNum(v) + "%"
}

func fmtValor(v float64, unidade string) string {
	if unidade == "" {
		return fmtNum(v)
	}
	if unidade == "%" {
		return fmtNum(v) + "%"
	}
	return fmtNum(v) + " " + unidade
}
