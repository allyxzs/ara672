<p align="center">
  <img src="assets/demo.gif" width="820" alt="Cockpit do ARA 672 ligando: os ponteiros dos quatro instrumentos varrem do repouso até a variação de cada fonte e a série de Vendas voa no horizonte artificial">
</p>

<p align="center">
  <img src="assets/logo.svg" width="96" alt="Instrumento redondo de cockpit com ponteiro âmbar sobre painel escuro rebitado e plaqueta ARA 672">
</p>

<h1 align="center">ARA 672 — Dashboard Automático</h1>

<p align="center"><em>O cockpit dos seus números: painéis montados sozinhos a partir das suas fontes.</em></p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Painel de instrumentos do ARA 672: Vendas +23,68%, Pedidos +21,78%, Conversão +19,73% e Devoluções -14,14%, horizonte artificial e interruptores">
</p>

O **Dashboard Automático** transforma **fontes de dados locais** — um JSON
seu com séries nomeadas (vendas por mês, pedidos por semana, conversão,
o que você medir) — num **painel de instrumentos** pronto, sem você
arrastar cartão nenhum: ele calcula os **KPIs** de cada fonte (total,
média, variação %, melhor/pior período, tendência), faz o
**comparativo atual × período anterior** e decide **sozinho o layout**
(colunas da grade, instrumento e tamanho de cada cartão conforme o nº e
o tipo de fonte).

É o agente **672** da família ARA **6xx de Automação & Integrações**:
Go só com a biblioteca padrão, sem nuvem, sem conta, sem telemetria.
**As fontes são arquivos locais seus** — nenhuma rede externa é
acessada, em nenhum comando; o servidor web escuta só em
`127.0.0.1:6720`.

## O voo de demonstração

`./bin/ara672 demo` monta o painel fictício de
[`exemplo/fontes-exemplo.json`](exemplo/fontes-exemplo.json) ("Voo da
loja — segundo semestre", referência fixa 2026-12-15) e imprime sempre
os mesmos valores, em qualquer máquina:

```text
ARA 672 — Dashboard Automático · cockpit de instrumentos
Painel: Voo da loja — segundo semestre (fontes fictícias locais, referência 2026-12-15)

Layout automático: 4 fontes → grade 2×2 (3–4 fontes: grade 2 colunas de instrumentos)
Ordem de destaque: Vendas › Pedidos › Conversão › Devoluções

◉ Vendas [horizonte artificial · serie · destaque]
  total 632 R$ mil · média 105,33 R$ mil · último 141 R$ mil (+71,95% vs primeiro)
  melhor dez (141 R$ mil) · pior jul (82 R$ mil) · tendência 12,06 R$ mil/período
  comparativo: atual 632 R$ mil × anterior 511 R$ mil = +23,68% · ponteiro a 56,83°
◉ Pedidos [altímetro · contador · destaque]
  total 9.310 un · média 1.551,67 un · último 2.045 un (+64,92% vs primeiro)
  melhor dez (2.045 un) · pior jul (1.240 un) · tendência 161,71 un/período
  comparativo: atual 9.310 un × anterior 7.645 un = +21,78% · ponteiro a 52,27°
◉ Conversão [velocímetro · taxa · normal]
  total 17,6% · média 2,93% · último 3,8% (+58,33% vs primeiro)
  melhor dez (3,8%) · pior jul (2,4%) · tendência 0,28%/período
  comparativo: atual 17,6% × anterior 14,7% = +19,73% · ponteiro a 47,35°
◉ Devoluções [velocímetro · taxa · normal]
  total 25,5% · média 4,25% · último 3,6% (-25% vs primeiro)
  melhor jul (4,8%) · pior dez (3,6%) · tendência -0,24%/período
  comparativo: atual 25,5% × anterior 29,7% = -14,14% · ponteiro a -33,94°

Maior alta: Vendas (+23,68%) · maior queda (ou menor alta): Devoluções (-14,14%)
Fontes são arquivos locais seus: nenhuma rede externa foi acessada.
```

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Painel de instrumentos SVG gerado pelo próprio ARA 672: medidores com ponteiro, horizonte artificial de Vendas e barras atual × anterior">
</p>

## O formato das fontes

Um JSON com a lista de fontes; `anterior` (mesmo tamanho de `valores`)
liga o comparativo, e `tipo` escolhe o instrumento do cartão:

```json
{
  "titulo": "Voo da loja — segundo semestre",
  "referencia": "2026-12-15",
  "fontes": [
    {"nome": "Vendas", "unidade": "R$ mil", "tipo": "serie",
     "periodos": ["jul", "ago", "set", "out", "nov", "dez"],
     "valores": [82, 88, 91, 104, 126, 141],
     "anterior": [70, 74, 79, 84, 96, 108]}
  ]
}
```

| Campo | Regra |
|---|---|
| `fontes` | 1 a 12 fontes, nomes únicos |
| `tipo` | `serie` → horizonte artificial · `contador` → altímetro · `taxa` → velocímetro (padrão `serie`) |
| `valores` | 2 a 36 pontos numéricos |
| `periodos` | opcional; sem ele, viram `P1, P2, …` |
| `anterior` | opcional; mesmo tamanho de `valores` |

**Layout automático:** 1 fonte = painel único · 2 = lado a lado ·
3–4 = grade 2 colunas · 5–9 = 3 colunas · 10+ = 4 colunas. Fonte com
|variação| ≥ 20% ganha cartão `destaque`; a ordem de destaque ordena
por |variação vs anterior| (ou último × primeiro, sem anterior). O
ponteiro do medidor mapeia −50%…+50% para −120°…+120°, com trava nas
pontas.

## Como rodar

Pré-requisito: Go 1.22+ (o lançador compila na primeira chamada).
Python 3 + Pillow só para regenerar print/GIF (`make assets`).

```sh
./bin/ara672 demo                                  # demonstração offline
./bin/ara672 montar exemplo/fontes-exemplo.json    # painel em JSON
./bin/ara672 serve                                 # cockpit em http://127.0.0.1:6720
./bin/ara672 grafico                               # regrava assets/grafico.svg
./bin/ara672 --version
make check                                         # vet + testes + diff do gráfico
```

No cockpit web, cada fonte vira um **instrumento redondo** no painel
escuro rebitado: o ponteiro lê a variação, a plaqueta gravada diz o
nome, clicar lê a ficha completa (total, média, melhor/pior, tendência,
comparativo), o **horizonte artificial** desenha a série principal
(atual × anterior tracejado) e o interruptor **PONTEIROS** põe os
medidores em repouso ou de volta à leitura. O JSON das fontes é
editável na página e remonta o painel via API local.

## API (só 127.0.0.1:6720)

| Rota | O que faz |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara672","porta":6720}` |
| `GET /api/demo` | painel da demonstração em JSON |
| `POST /api/montar` | recebe o JSON das fontes e devolve o painel (KPIs, layout, comparativos) |

Corpo limitado a 1 MiB, `Cache-Control: no-store`, sem log de acesso.

## Testes

`make test` (ou `go test ./...`) roda 11 testes: KPIs conferidos da
demo (totais, variações, extremos), regras de layout automático, trava
do ponteiro, fonte sem anterior, tendência por mínimos quadrados,
validações de entrada, demo/gráfico determinísticos, formatação pt-BR
e o servidor (health exato, demo, POST montar válido/inválido, página
do cockpit). O CI (`.github/workflows/ci.yml`, ubuntu-24.04) roda
testes + demo + `montar` no exemplo + diff do `grafico.svg`.

## Privacidade

Tudo roda **na sua máquina**: as fontes são arquivos locais seus, o
servidor escuta só em `127.0.0.1`, não há CDN, conta, telemetria nem
qualquer chamada de rede externa — nem na CLI, nem na página, nem na
API. Seus números não saem do cockpit.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
