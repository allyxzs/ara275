// ARA 275 — Profissões em Rede: comunidades de prática por área,
// casos e mentorias, local e privado.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

const ajuda = `ARA 275 Profissões em Rede — comunidades de prática por área.

Uso: ara275 <comando> [opções]

Comandos:
  demo                        demonstração offline (profissionais fictícios)
  rede ARQUIVO.json           comunidades, mentorias e casos da sua lista
  grafico [ARQUIVO]           gera assets/grafico.svg (ou o caminho dado)
  serve [--porta N]           interface web em 127.0.0.1:2750
  --version / --help

Tudo local: nenhum contato externo é feito pela ferramenta.
`

func imprimirJSON(valor any) {
	dados, _ := json.MarshalIndent(valor, "", "  ")
	fmt.Println(string(dados))
}

func executar(args []string) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Print(ajuda)
		return 0
	}
	if args[0] == "--version" || args[0] == "version" {
		fmt.Println("ara275", versao)
		return 0
	}
	switch args[0] {
	case "demo":
		imprimirJSON(demo())
	case "rede":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "erro: uso: ara275 rede ARQUIVO.json")
			return 1
		}
		conteudo, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			return 1
		}
		var entrada Entrada
		if err := json.Unmarshal(conteudo, &entrada); err != nil {
			fmt.Fprintln(os.Stderr, "erro: JSON inválido:", err)
			return 1
		}
		resultado, err := analisar(entrada)
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			return 1
		}
		imprimirJSON(resultado)
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if pai := filepath.Dir(destino); pai != "." {
			_ = os.MkdirAll(pai, 0o755)
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			return 1
		}
		fmt.Println("gráfico em", destino)
	case "serve":
		porta := portaPadrao
		for i := 1; i < len(args); i++ {
			if args[i] == "--porta" && i+1 < len(args) {
				n, err := strconv.Atoi(args[i+1])
				if err != nil {
					fmt.Fprintln(os.Stderr, "erro: --porta precisa de um número")
					return 1
				}
				porta = n
				i++
			} else {
				fmt.Fprintln(os.Stderr, "erro: opção desconhecida:", args[i])
				return 1
			}
		}
		if err := servir(porta); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			return 1
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		return 2
	}
	return 0
}

func main() {
	os.Exit(executar(os.Args[1:]))
}
