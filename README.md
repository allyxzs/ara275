# ARA 275 — Profissões em Rede

![Demonstração do ARA 275](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo: rede de nós ligados em grafite e ciano">

**Comunidades de prática por área — casos e mentorias, sem sair da sua máquina.**

O ARA 275 organiza uma rede de profissionais: agrupa as comunidades de
prática por área (quem são, quantos mentores, quantos casos), casa
mentorias entre quem oferece e quem busca na mesma área e, para cada
caso aberto, aponta quem da rede tem a especialidade do tema para ajudar
— ou avisa que falta especialista. É Go só com biblioteca padrão, local
e determinístico: nenhum contato externo é feito.

## O que ele faz

- **Comunidades de prática** — por área: membros, mentores, quem busca
  mentoria, casos abertos e resolvidos. Na interface, as áreas são
  pílulas clicáveis em grafite/ciano.
- **Mentorias pontuadas** — especialidade em comum vale 30 e a diferença
  de experiência soma; mentor precisa ter mais anos que o aprendiz.
- **Casos abertos com ajuda** — cada caso lista quem pode ajudar pelo
  tema; caso sem especialista na rede fica explícito, não some.
- **Quem ficou sem mentor** — lista de quem busca e não casou, para a
  comunidade recrutar mentores na área certa.
- **Segredos mascarados** — tokens/senhas em campos livres saem `••••`.

## Demonstração (valores conferidos)

A demo usa 9 profissionais fictícios em 4 áreas (Saúde ×3, Educação,
Engenharia e Direito ×2):

```console
$ ./bin/ara275 demo
```

Resultado: **7 casos abertos** (5 com especialista na rede, 2 sem —
modelagem BIM e alfabetização) e ninguém sem mentor. Mentoria mais
forte: **Marta → Caio (50 pontos)**, gestão de sala em comum e 22 × 2
anos de experiência; depois Lúcia → André (46) e Helena → Igor (45).

![Interface: grafite e ciano, áreas em pílulas](assets/print.png)

![Gráfico da demo](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+. Sem dependências externas.

```bash
./bin/ara275 demo                              # simulação local offline
./bin/ara275 rede exemplo/profissionais.json
./bin/ara275 grafico                           # regenera assets/grafico.svg
./bin/ara275 serve                             # http://127.0.0.1:2750
./bin/ara275 --version
```

A entrada é um JSON `{"profissionais": [...]}`; cada profissional tem
`nome`, `area`, `especialidades`, `anos`, `oferece_mentoria`,
`busca_mentoria` e `casos` (`titulo`, `tema`, `resolvido`).

## Interface web

`./bin/ara275 serve` sobe o painel em **http://127.0.0.1:2750** (somente
localhost): áreas em pílulas filtráveis, mentorias sugeridas, casos
abertos com quem pode ajudar e formulário para colar sua rede em JSON.

API JSON local:

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok": true, "agente": "ara275", "porta": 2750}` |
| `GET /api/demo` | comunidades, mentorias e casos da demo (simulação local) |
| `POST /api/rede` | corpo `{"profissionais": [...]}` → análise completa |

## Testes

```bash
make test    # go vet + go test: núcleo, mentorias, casos, servidor
make check   # testes + grafico byte a byte + demo + exemplo
```

## Privacidade

Local e privado por construção: a lista é lida do seu disco ou do
formulário local, a interface escuta só em `127.0.0.1` e a ferramenta
não fala com ninguém — a apresentação entre mentor e aprendiz é sua.
Sem contas, sem telemetria, sem nuvem. Casos de saúde/direito aqui são
organização da comunidade, não orientação profissional.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
