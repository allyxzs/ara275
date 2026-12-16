package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDemoDeterministicaEValores(t *testing.T) {
	a, _ := json.Marshal(demo())
	b, _ := json.Marshal(demo())
	if string(a) != string(b) {
		t.Fatal("demo não é determinística")
	}
	d := demo()
	if d.TotalProfiss != 9 || d.TotalAreas != 4 || len(d.CasosAbertos) != 7 {
		t.Fatalf("totais inesperados: %+v", d)
	}
	if len(d.SemMentor) != 0 {
		t.Fatalf("ninguém deveria ficar sem mentor: %v", d.SemMentor)
	}
	topo := d.Mentorias[0]
	if topo.Mentor != "Marta" || topo.Aprendiz != "Caio" || topo.Pontos != 50 {
		t.Fatalf("mentoria topo inesperada: %+v", topo)
	}
}

func TestComunidades(t *testing.T) {
	d := demo()
	for _, c := range d.Comunidades {
		if c.Area == "Saúde" && (c.Membros != 3 || c.Mentores != 2 || c.CasosAbertos != 2) {
			t.Fatalf("comunidade Saúde inesperada: %+v", c)
		}
	}
}

func TestMentoriaExigeMesmaAreaEMaisExperiencia(t *testing.T) {
	r, err := analisar(Entrada{Profissionais: []Profissional{
		{Nome: "A", Area: "Saúde", Anos: 2, OfereceMentoria: true, Especialidades: []string{"triagem"}},
		{Nome: "B", Area: "Saúde", Anos: 5, BuscaMentoria: true, Especialidades: []string{"triagem"}},
		{Nome: "C", Area: "Direito", Anos: 1, BuscaMentoria: true, Especialidades: []string{"triagem"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Mentorias) != 0 || len(r.SemMentor) != 2 {
		t.Fatalf("não deveria casar: %+v", r.Mentorias)
	}
}

func TestCasoSemEspecialista(t *testing.T) {
	d := demo()
	achou := false
	for _, c := range d.CasosAbertos {
		if c.Tema == "modelagem bim" && len(c.QuemAjuda) == 0 {
			achou = true
		}
	}
	if !achou {
		t.Fatal("caso de BIM deveria estar sem especialista")
	}
}

func TestValidacaoEMascaramento(t *testing.T) {
	if _, err := analisar(Entrada{}); err == nil {
		t.Fatal("lista vazia deveria falhar")
	}
	if _, err := analisar(Entrada{Profissionais: []Profissional{
		{Nome: "A", Area: "Saúde"}, {Nome: "a", Area: "Direito"},
	}}); err == nil {
		t.Fatal("nome repetido deveria falhar")
	}
	r, err := analisar(Entrada{Profissionais: []Profissional{
		{Nome: "A", Area: "Saúde", Nota: "meu token=segredo123 aqui"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	dados, _ := json.Marshal(r)
	if strings.Contains(string(dados), "segredo123") || !strings.Contains(string(dados), "••••") {
		t.Fatalf("segredo não mascarado: %s", dados)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "Saúde") {
		t.Fatal("gráfico inesperado")
	}
}

func TestCLI(t *testing.T) {
	if executar([]string{"--version"}) != 0 {
		t.Fatal("--version deveria sair 0")
	}
	if executar([]string{"inexistente"}) != 2 {
		t.Fatal("comando desconhecido deveria sair 2")
	}
}
