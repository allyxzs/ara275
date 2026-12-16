// Núcleo do ARA 275 — Profissões em Rede.
//
// Comunidades de prática por área: agrupa profissionais, casa mentorias
// (quem oferece × quem busca, mesma área) e aponta quem pode ajudar nos
// casos abertos. Tudo local e determinístico; nenhum contato externo.
package main

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

const versao = "1.0.0"
const portaPadrao = 2750
const dataReferencia = "2026-12-16"

type Caso struct {
	Titulo    string `json:"titulo"`
	Tema      string `json:"tema"`
	Resolvido bool   `json:"resolvido"`
}

type Profissional struct {
	Nome            string   `json:"nome"`
	Area            string   `json:"area"`
	Especialidades  []string `json:"especialidades"`
	Anos            int      `json:"anos"`
	OfereceMentoria bool     `json:"oferece_mentoria"`
	BuscaMentoria   bool     `json:"busca_mentoria"`
	Casos           []Caso   `json:"casos"`
	Nota            string   `json:"nota,omitempty"`
}

type Entrada struct {
	Profissionais []Profissional `json:"profissionais"`
}

var reSegredo = regexp.MustCompile(`(?i)\b(token|senha|password|secret|api[_-]?key|bearer)\b\s*[:=]?\s*\S+`)

func mascarar(texto string) string {
	return reSegredo.ReplaceAllString(texto, "$1=••••")
}

func normalizar(lista []string) []string {
	saida := []string{}
	for _, item := range lista {
		item = strings.ToLower(strings.TrimSpace(item))
		if item != "" {
			saida = append(saida, item)
		}
	}
	return saida
}

func validar(entrada Entrada) ([]Profissional, error) {
	if len(entrada.Profissionais) == 0 {
		return nil, fmt.Errorf("informe uma lista 'profissionais' com pelo menos 1 pessoa")
	}
	nomes := map[string]bool{}
	saida := make([]Profissional, 0, len(entrada.Profissionais))
	for i, p := range entrada.Profissionais {
		p.Nome = strings.TrimSpace(p.Nome)
		p.Area = strings.TrimSpace(p.Area)
		if p.Nome == "" || p.Area == "" {
			return nil, fmt.Errorf("profissional %d: 'nome' e 'area' são obrigatórios", i+1)
		}
		if nomes[strings.ToLower(p.Nome)] {
			return nil, fmt.Errorf("nome repetido: %s", p.Nome)
		}
		nomes[strings.ToLower(p.Nome)] = true
		if p.Anos < 0 || p.Anos > 70 {
			return nil, fmt.Errorf("%s: 'anos' deve estar entre 0 e 70", p.Nome)
		}
		p.Especialidades = normalizar(p.Especialidades)
		for j := range p.Casos {
			p.Casos[j].Titulo = strings.TrimSpace(p.Casos[j].Titulo)
			p.Casos[j].Tema = strings.ToLower(strings.TrimSpace(p.Casos[j].Tema))
			if p.Casos[j].Titulo == "" || p.Casos[j].Tema == "" {
				return nil, fmt.Errorf("%s: caso precisa de 'titulo' e 'tema'", p.Nome)
			}
		}
		p.Nota = mascarar(p.Nota)
		saida = append(saida, p)
	}
	return saida, nil
}

type Comunidade struct {
	Area         string   `json:"area"`
	Membros      int      `json:"membros"`
	Mentores     int      `json:"mentores"`
	Buscam       int      `json:"buscam_mentoria"`
	CasosAbertos int      `json:"casos_abertos"`
	CasosResolv  int      `json:"casos_resolvidos"`
	Nomes        []string `json:"nomes"`
}

type Mentoria struct {
	Mentor       string   `json:"mentor"`
	Aprendiz     string   `json:"aprendiz"`
	Area         string   `json:"area"`
	Pontos       int      `json:"pontos"`
	EmComum      []string `json:"especialidades_em_comum"`
	AnosMentor   int      `json:"anos_mentor"`
	AnosAprendiz int      `json:"anos_aprendiz"`
}

type CasoAberto struct {
	Titulo    string   `json:"titulo"`
	Tema      string   `json:"tema"`
	Area      string   `json:"area"`
	QuemPediu string   `json:"quem_pediu"`
	QuemAjuda []string `json:"quem_pode_ajudar"`
}

type Resultado struct {
	Agente          string            `json:"agente"`
	DataReferencia  string            `json:"data_referencia"`
	TotalProfiss    int               `json:"total_profissionais"`
	TotalAreas      int               `json:"total_areas"`
	Comunidades     []Comunidade      `json:"comunidades"`
	Mentorias       []Mentoria        `json:"mentorias"`
	SemMentor       []string          `json:"sem_mentor"`
	CasosAbertos    []CasoAberto      `json:"casos_abertos"`
	NotasMascaradas map[string]string `json:"notas_mascaradas"`
	Aviso           string            `json:"aviso"`
	SimulacaoLocal  bool              `json:"simulacao_local,omitempty"`
	Rotulo          string            `json:"rotulo,omitempty"`
}

func analisar(entrada Entrada) (Resultado, error) {
	profissionais, err := validar(entrada)
	if err != nil {
		return Resultado{}, err
	}
	porArea := map[string]*Comunidade{}
	areas := []string{}
	for _, p := range profissionais {
		c, ok := porArea[p.Area]
		if !ok {
			c = &Comunidade{Area: p.Area, Nomes: []string{}}
			porArea[p.Area] = c
			areas = append(areas, p.Area)
		}
		c.Membros++
		c.Nomes = append(c.Nomes, p.Nome)
		if p.OfereceMentoria {
			c.Mentores++
		}
		if p.BuscaMentoria {
			c.Buscam++
		}
		for _, caso := range p.Casos {
			if caso.Resolvido {
				c.CasosResolv++
			} else {
				c.CasosAbertos++
			}
		}
	}
	sort.Strings(areas)
	comunidades := []Comunidade{}
	for _, area := range areas {
		comunidades = append(comunidades, *porArea[area])
	}

	mentorias := []Mentoria{}
	comMentor := map[string]bool{}
	for _, mentor := range profissionais {
		if !mentor.OfereceMentoria {
			continue
		}
		for _, aprendiz := range profissionais {
			if !aprendiz.BuscaMentoria || aprendiz.Nome == mentor.Nome ||
				!strings.EqualFold(aprendiz.Area, mentor.Area) ||
				mentor.Anos <= aprendiz.Anos {
				continue
			}
			comuns := []string{}
			for _, e := range mentor.Especialidades {
				for _, outra := range aprendiz.Especialidades {
					if e == outra {
						comuns = append(comuns, e)
					}
				}
			}
			pontos := len(comuns)*30 + (mentor.Anos - aprendiz.Anos)
			if pontos > 100 {
				pontos = 100
			}
			mentorias = append(mentorias, Mentoria{
				Mentor: mentor.Nome, Aprendiz: aprendiz.Nome, Area: mentor.Area,
				Pontos: pontos, EmComum: comuns,
				AnosMentor: mentor.Anos, AnosAprendiz: aprendiz.Anos,
			})
			comMentor[aprendiz.Nome] = true
		}
	}
	sort.Slice(mentorias, func(i, j int) bool {
		if mentorias[i].Pontos != mentorias[j].Pontos {
			return mentorias[i].Pontos > mentorias[j].Pontos
		}
		if mentorias[i].Mentor != mentorias[j].Mentor {
			return mentorias[i].Mentor < mentorias[j].Mentor
		}
		return mentorias[i].Aprendiz < mentorias[j].Aprendiz
	})
	semMentor := []string{}
	for _, p := range profissionais {
		if p.BuscaMentoria && !comMentor[p.Nome] {
			semMentor = append(semMentor, p.Nome)
		}
	}

	casosAbertos := []CasoAberto{}
	for _, p := range profissionais {
		for _, caso := range p.Casos {
			if caso.Resolvido {
				continue
			}
			ajuda := []string{}
			for _, outro := range profissionais {
				if outro.Nome == p.Nome {
					continue
				}
				for _, e := range outro.Especialidades {
					if e == caso.Tema {
						ajuda = append(ajuda, outro.Nome)
					}
				}
			}
			sort.Strings(ajuda)
			casosAbertos = append(casosAbertos, CasoAberto{
				Titulo: caso.Titulo, Tema: caso.Tema, Area: p.Area,
				QuemPediu: p.Nome, QuemAjuda: ajuda,
			})
		}
	}
	sort.Slice(casosAbertos, func(i, j int) bool {
		if len(casosAbertos[i].QuemAjuda) != len(casosAbertos[j].QuemAjuda) {
			return len(casosAbertos[i].QuemAjuda) > len(casosAbertos[j].QuemAjuda)
		}
		return casosAbertos[i].Titulo < casosAbertos[j].Titulo
	})

	notas := map[string]string{}
	for _, p := range profissionais {
		if p.Nota != "" {
			notas[p.Nome] = p.Nota
		}
	}
	return Resultado{
		Agente: "ara275", DataReferencia: dataReferencia,
		TotalProfiss: len(profissionais), TotalAreas: len(areas),
		Comunidades: comunidades, Mentorias: mentorias, SemMentor: semMentor,
		CasosAbertos: casosAbertos, NotasMascaradas: notas,
		Aviso: "Organização local da sua lista; nenhum contato externo foi feito.",
	}, nil
}
