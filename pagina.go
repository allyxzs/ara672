package main

import (
	"encoding/json"
	"fmt"
	"html"
	"math"
	"strings"
)

// paginaHTML monta o cockpit: painel escuro rebitado, instrumentos
// redondos com ponteiro = KPI, horizonte artificial com a série
// principal, plaquetas gravadas e interruptores. Clicar num
// instrumento lê a ficha na plaqueta central; o interruptor
// ATUAL/ANTERIOR gira os ponteiros para a variação do período.
// O JSON editável chama /api/montar (só nesta máquina).

func instrumentoHTML(k KPI) string {
	var ticks strings.Builder
	for _, g := range []float64{-120, -60, 0, 60, 120} {
		x1, y1 := pontoCirculo(90, 90, 68, g)
		x2, y2 := pontoCirculo(90, 90, 56, g)
		fmt.Fprintf(&ticks, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#e8e2d0" stroke-width="3"/>`, x1, y1, x2, y2)
	}
	detalhe := fmt.Sprintf("total %s · média %s · último %s (%s vs primeiro) · melhor %s (%s) · pior %s (%s) · tendência %s/período",
		fmtValor(k.Total, k.Unidade), fmtValor(k.Media, k.Unidade), fmtValor(k.Ultimo, k.Unidade),
		fmtPct(k.VariacaoPct), k.MelhorPeriodo, fmtValor(k.MelhorValor, k.Unidade),
		k.PiorPeriodo, fmtValor(k.PiorValor, k.Unidade), fmtValor(k.TendenciaPorPeriodo, k.Unidade))
	if k.TemAnterior {
		detalhe += fmt.Sprintf(" · atual × anterior %s (%s × %s)", fmtPct(k.VariacaoPeriodoPct),
			fmtValor(k.Total, k.Unidade), fmtValor(k.TotalAnterior, k.Unidade))
	}
	return fmt.Sprintf(`<button type="button" class="instrumento" data-nome="%s" data-detalhe="%s" data-angulo="%.1f" aria-label="Instrumento %s">
<svg viewBox="0 0 180 180" aria-hidden="true">
<circle cx="90" cy="90" r="84" fill="#101418" stroke="#3d4750" stroke-width="7"/>
<circle cx="90" cy="90" r="74" fill="none" stroke="#c8b280" stroke-width="1.5"/>%s
<g class="ponteiro" style="transform:rotate(%.1fdeg)"><line x1="90" y1="90" x2="90" y2="34" stroke="#f0b429" stroke-width="5" stroke-linecap="round"/></g>
<circle cx="90" cy="90" r="9" fill="#22282e" stroke="#c8b280" stroke-width="2"/>
<text x="90" y="138" text-anchor="middle" font-family="monospace" font-size="17" font-weight="bold" fill="#f0b429">%s</text>
</svg>
<span class="plaqueta-inst">%s</span>
<small>%s · %s · total %s</small></button>`,
		html.EscapeString(k.Nome), html.EscapeString(detalhe), k.AnguloPonteiro,
		html.EscapeString(k.Nome), ticks.String(), k.AnguloPonteiro,
		html.EscapeString(fmtPct(varDestaque(k))),
		html.EscapeString(strings.ToUpper(k.Nome)),
		html.EscapeString(k.Instrumento), html.EscapeString(k.Tamanho),
		html.EscapeString(fmtValor(k.Total, k.Unidade)))
}

func horizonteHTML(e *Entrada) string {
	f := e.Fontes[0]
	const hw, hh = 760.0, 190.0
	minV, maxV := f.Valores[0], f.Valores[0]
	for _, v := range append(append([]float64{}, f.Valores...), f.Anterior...) {
		minV, maxV = math.Min(minV, v), math.Max(maxV, v)
	}
	linha := func(valores []float64) string {
		pts := make([]string, len(valores))
		for i, v := range valores {
			x := 50 + float64(i)*(hw-100)/float64(len(valores)-1)
			y := hh - 26 - (v-minV)/(maxV-minV)*(hh-52)
			pts[i] = fmt.Sprintf("%.1f,%.1f", x, y)
		}
		return strings.Join(pts, " ")
	}
	ant := ""
	if len(f.Anterior) > 0 {
		ant = fmt.Sprintf(`<polyline points="%s" fill="none" stroke="#e8e2d0" stroke-width="2" stroke-dasharray="7 6"/>`, linha(f.Anterior))
	}
	var rotulos strings.Builder
	for i, per := range f.Periodos {
		x := 50 + float64(i)*(hw-100)/float64(len(f.Periodos)-1)
		fmt.Fprintf(&rotulos, `<text x="%.0f" y="182" text-anchor="middle" font-family="monospace" font-size="12" fill="#e8e2d0">%s</text>`, x, html.EscapeString(per))
	}
	return fmt.Sprintf(`<svg viewBox="0 0 760 190" class="horizonte-svg" role="img" aria-label="Horizonte artificial com a série %s">
<rect x="4" y="4" width="752" height="182" rx="90" fill="#2e5f7a" stroke="#3d4750" stroke-width="6"/>
<path d="M 12 118 L 748 74 L 748 178 L 12 178 Z" fill="#6b4a2b"/>
<line x1="330" y1="95" x2="430" y2="95" stroke="#f0b429" stroke-width="4"/>
<line x1="380" y1="82" x2="380" y2="108" stroke="#f0b429" stroke-width="4"/>%s
<polyline points="%s" fill="none" stroke="#f0b429" stroke-width="3.5"/>%s</svg>`,
		html.EscapeString(f.Nome), ant, linha(f.Valores), rotulos.String())
}

func paginaHTML() string {
	e, p := demoPainel()
	var instrumentos strings.Builder
	for _, k := range p.KPIs {
		instrumentos.WriteString(instrumentoHTML(k))
	}
	jsonEditavel, _ := json.MarshalIndent(e, "", "  ")
	resumo := fmt.Sprintf("%s · %d fontes · layout automático %d×%d (%s) · destaque: %s · maior alta %s · referência %s",
		p.Titulo, p.Fontes, p.Layout.Colunas, p.Layout.Linhas, p.Layout.Regra,
		strings.Join(p.Layout.OrdemDestaque, " › "), p.MaiorAlta, p.Referencia)
	pagina := modeloPagina
	pagina = strings.Replace(pagina, "__RESUMO__", html.EscapeString(resumo), 1)
	pagina = strings.Replace(pagina, "__COLUNAS__", fmt.Sprint(p.Layout.Colunas), 1)
	pagina = strings.Replace(pagina, "__INSTRUMENTOS__", instrumentos.String(), 1)
	pagina = strings.Replace(pagina, "__HORIZONTE__", horizonteHTML(e), 1)
	pagina = strings.Replace(pagina, "__JSON__", html.EscapeString(string(jsonEditavel)), 1)
	return pagina
}

const modeloPagina = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 672 — Dashboard Automático · cockpit</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family: Georgia, "Times New Roman", serif; background:#0d1013; color:#e8e2d0; padding:18px; }
  .cockpit { max-width:1180px; margin:0 auto; position:relative; border-radius:26px; padding:26px 28px 30px;
    background:
      radial-gradient(circle at 22px 22px, #454f57 4px, #101418 5px, transparent 6px),
      radial-gradient(circle at calc(100% - 22px) 22px, #454f57 4px, #101418 5px, transparent 6px),
      radial-gradient(circle at 22px calc(100% - 22px), #454f57 4px, #101418 5px, transparent 6px),
      radial-gradient(circle at calc(100% - 22px) calc(100% - 22px), #454f57 4px, #101418 5px, transparent 6px),
      repeating-linear-gradient(0deg, rgba(255,255,255,.015) 0 2px, transparent 2px 5px),
      linear-gradient(#262d33, #1a2025);
    border:3px solid #3d4750; box-shadow: inset 0 0 0 2px #101418, 0 18px 44px rgba(0,0,0,.6); }
  .placa { display:flex; flex-wrap:wrap; gap:14px; align-items:center; justify-content:space-between;
    border-bottom:2px solid #c8b280; padding-bottom:12px; }
  h1 { margin:0; font-size:30px; letter-spacing:.5px; } h1 .num { color:#f0b429; }
  .slogan { margin:4px 0 0; font-style:italic; color:#c9cfc4; }
  .luzes { display:flex; gap:10px; align-items:center; font-family:monospace; font-size:12px; color:#9aa5ad; }
  .luz { width:14px; height:14px; border-radius:50%; background:#57c46a; box-shadow:0 0 12px #57c46a; border:2px solid #101418; }
  .resumo { font-family:monospace; font-size:13px; background:#101418; border:1px solid #3d4750;
    border-radius:6px; padding:10px 12px; margin:14px 0; overflow-x:auto; white-space:nowrap; color:#e8e2d0; }
  .grade { display:grid; grid-template-columns:repeat(__COLUNAS__, 1fr); gap:18px; }
  @media (max-width:760px){ .grade{grid-template-columns:1fr 1fr;} }
  .instrumento { background:#171c20; border:2px solid #101418; border-radius:16px; padding:14px 10px 12px;
    cursor:pointer; color:#e8e2d0; font-family:monospace; box-shadow: inset 0 2px 8px rgba(0,0,0,.7); }
  .instrumento svg { width:100%; max-width:210px; display:block; margin:0 auto; }
  .instrumento .ponteiro { transform-origin:90px 90px; transition:transform .8s cubic-bezier(.3,1.6,.5,1); }
  .instrumento.selecionado { outline:3px solid #f0b429; outline-offset:2px; }
  .plaqueta-inst { display:block; margin:10px auto 4px; max-width:190px; background:#1c2126;
    border:1px solid #c8b280; border-radius:3px; padding:4px 6px; font-size:13px; letter-spacing:2px; }
  .instrumento small { color:#9aa5ad; font-size:11px; }
  .horizonte { margin-top:20px; background:#101418; border:2px solid #101418; border-radius:16px; padding:14px; }
  .horizonte h2, .painel h2 { margin:0 0 10px; font-size:16px; color:#c8b280; letter-spacing:1px; }
  .horizonte-svg { width:100%; display:block; }
  .interruptores { display:flex; gap:26px; flex-wrap:wrap; margin-top:16px; align-items:center;
    background:#171c20; border:1px solid #3d4750; border-radius:12px; padding:12px 16px; font-family:monospace; font-size:12px; }
  .interruptor { display:flex; align-items:center; gap:10px; background:none; border:none; color:#e8e2d0;
    font-family:monospace; font-size:12px; cursor:pointer; letter-spacing:1px; }
  .chave { width:22px; height:40px; border-radius:5px; background:#101418; border:2px solid #3d4750; position:relative; }
  .chave::after { content:""; position:absolute; left:50%; top:3px; width:8px; height:18px; border-radius:4px;
    background:linear-gradient(#e8e2d0,#8a8f94); transform:translateX(-50%); transition:top .2s; }
  .interruptor.ligado .chave::after { top:15px; }
  .plaqueta { min-height:26px; margin:14px 2px 0; font-family:monospace; font-size:13px; color:#f0e6c8; }
  .inferior { display:grid; grid-template-columns:1fr 1fr; gap:16px; margin-top:16px; }
  @media (max-width:820px){ .inferior{grid-template-columns:1fr;} }
  .painel { background:#101418; border:1px solid #3d4750; border-radius:12px; padding:14px; }
  textarea { width:100%; height:280px; background:#0b0e11; color:#d8e2d0; border:1px solid #3d4750;
    border-radius:8px; padding:10px; font-family:monospace; font-size:12px; }
  button.acao { font-family:Georgia,serif; font-size:15px; cursor:pointer; border-radius:8px; margin-top:10px;
    padding:9px 16px; border:2px solid #c8b280; background:#262d33; color:#e8e2d0; }
  button.acao:hover { background:#313a41; }
  #diario { font-family:monospace; font-size:12px; line-height:1.65; height:330px; overflow-y:auto; white-space:pre-wrap; color:#c9cfc4; }
  #diario .erro { color:#ff9d97; }
  .nota { color:#9aa5ad; font-size:13px; margin-top:14px; } code { color:#f0e6c8; }
</style>
</head>
<body>
<main class="cockpit">
  <div class="placa">
    <div>
      <h1><span class="num">ARA 672</span> — Dashboard Automático</h1>
      <p class="slogan">O cockpit dos seus números: painéis montados sozinhos a partir das suas fontes.</p>
    </div>
    <div class="luzes"><span class="luz" aria-hidden="true"></span> instrumentos vivos · só nesta máquina (127.0.0.1:6720)</div>
  </div>

  <p class="resumo">__RESUMO__</p>

  <section class="grade" aria-label="Instrumentos do painel">__INSTRUMENTOS__</section>

  <section class="horizonte">
    <h2>HORIZONTE ARTIFICIAL — SÉRIE PRINCIPAL (— ATUAL · - - ANTERIOR)</h2>
    __HORIZONTE__
  </section>

  <section class="interruptores" aria-label="Interruptores do cockpit">
    <button type="button" class="interruptor ligado" id="sw-ponteiros"><span class="chave"></span> PONTEIROS NA VARIAÇÃO</button>
    <span>Toque num instrumento para ler a ficha dele na plaqueta. Ponteiro à direita = alta vs período anterior.</span>
  </section>
  <p class="plaqueta" id="plaqueta">Plaqueta: aguardando leitura de instrumento…</p>

  <div class="inferior">
    <section class="painel">
      <h2>FONTES LOCAIS — JSON</h2>
      <textarea id="json" spellcheck="false" aria-label="Fontes em JSON">__JSON__</textarea>
      <button type="button" class="acao" id="btn-montar">Remontar o painel</button>
      <p class="nota">As fontes são <strong>arquivos locais seus</strong>: o JSON é enviado só para
      <code>127.0.0.1</code> nesta máquina. Nenhuma rede externa, nenhuma conta, nenhuma telemetria.</p>
    </section>
    <section class="painel">
      <h2>DIÁRIO DE BORDO</h2>
      <div id="diario">Aguardando remontagem… edite as fontes e aperte “Remontar o painel”.</div>
    </section>
  </div>
</main>
<script>
(function(){
  var plaqueta = document.getElementById('plaqueta');
  var diario = document.getElementById('diario');
  document.querySelectorAll('.instrumento').forEach(function(inst){
    inst.addEventListener('click', function(){
      document.querySelectorAll('.instrumento.selecionado').forEach(function(e){e.classList.remove('selecionado');});
      inst.classList.add('selecionado');
      plaqueta.textContent = inst.getAttribute('data-nome') + ' — ' + inst.getAttribute('data-detalhe');
    });
  });
  var sw = document.getElementById('sw-ponteiros');
  sw.addEventListener('click', function(){
    var ligado = sw.classList.toggle('ligado');
    document.querySelectorAll('.instrumento').forEach(function(inst){
      var ang = ligado ? inst.getAttribute('data-angulo') : '-120';
      inst.querySelector('.ponteiro').style.transform = 'rotate(' + ang + 'deg)';
    });
    plaqueta.textContent = ligado ? 'Ponteiros de volta à variação de cada fonte.'
      : 'Ponteiros em repouso (interruptor desligado) — ligue para ler as variações.';
  });
  document.getElementById('btn-montar').addEventListener('click', function(){
    fetch('/api/montar', {method:'POST', headers:{'Content-Type':'application/json'},
      body: document.getElementById('json').value}).then(function(r){
        return r.json().then(function(j){ return {status:r.status, corpo:j}; });
      }).then(function(res){
        if(res.status !== 200){
          diario.innerHTML = '';
          var s = document.createElement('span'); s.className = 'erro';
          s.textContent = 'Luz vermelha: ' + (res.corpo.erro || res.status);
          diario.appendChild(s); return;
        }
        var p = res.corpo, linhas = [p.titulo + ' · layout ' + p.layout.colunas + '×' + p.layout.linhas +
          ' (' + p.layout.regra + ')', 'destaque: ' + p.layout.ordem_destaque.join(' › '), ''];
        p.kpis.forEach(function(k){
          linhas.push(k.nome + ' [' + k.instrumento + '] total ' + k.total +
            ' · média ' + k.media + ' · variação ' + k.variacao_pct + '%' +
            (k.tem_anterior ? ' · vs anterior ' + k.variacao_periodo_pct + '%' : '') +
            ' · melhor ' + k.melhor_periodo + ' · pior ' + k.pior_periodo);
        });
        linhas.push('', 'maior alta: ' + p.maior_alta + ' · maior queda: ' + p.maior_queda);
        diario.textContent = linhas.join('\n');
      }).catch(function(e){ diario.textContent = 'Falha ao falar com o cockpit local: ' + e; });
  });
})();
</script>
</body>
</html>
`
