package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const versao = "1.0.0"

const ajuda = `ARA 672 — Dashboard Automático
O cockpit dos seus números: painéis montados sozinhos a partir das suas fontes.

Uso:
  ara672 demo                        voo de demonstração determinístico offline
  ara672 montar <fontes.json>        monta o painel (KPIs, comparativos, layout) em JSON
  ara672 serve [porta]               cockpit web em http://127.0.0.1:6720
  ara672 grafico [arquivo]           painel de instrumentos SVG da demo
                                     (padrão: assets/grafico.svg)
  ara672 --version                   mostra a versão
  ara672 help                        esta ajuda

As fontes são arquivos JSON locais seus (séries nomeadas com valores por
período e, se quiser, o período anterior). Nenhuma rede externa é acessada:
o servidor escuta só em 127.0.0.1 e nada sai da sua máquina.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 672 Dashboard Automático %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "montar":
		if len(args) != 2 {
			fmt.Fprintln(os.Stderr, "erro: informe o arquivo de fontes (ex.: exemplo/fontes-exemplo.json)")
			os.Exit(2)
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			falhar(err)
		}
		_, painel, err := analisar(dados)
		if err != nil {
			falhar(err)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(painel); err != nil {
			falhar(err)
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := 6720
		if len(args) > 1 {
			var p int
			if _, err := fmt.Sscanf(args[1], "%d", &p); err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}
