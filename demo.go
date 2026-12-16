package main

// Demo determinística offline: 9 profissionais fictícios em 4 áreas.
func entradaDemo() Entrada {
	return Entrada{Profissionais: []Profissional{
		{Nome: "Helena", Area: "Saúde", Anos: 18, OfereceMentoria: true,
			Especialidades: []string{"triagem", "saúde da família"},
			Casos:          []Caso{{Titulo: "Protocolo de triagem em UBS lotada", Tema: "triagem", Resolvido: true}}},
		{Nome: "Igor", Area: "Saúde", Anos: 3, BuscaMentoria: true,
			Especialidades: []string{"triagem", "prontuário eletrônico"},
			Casos:          []Caso{{Titulo: "Fila de triagem estourando às segundas", Tema: "triagem"}}},
		{Nome: "Marta", Area: "Educação", Anos: 22, OfereceMentoria: true,
			Especialidades: []string{"alfabetização", "gestão de sala"},
			Casos:          []Caso{{Titulo: "Turma multisseriada sem material", Tema: "alfabetização"}}},
		{Nome: "Caio", Area: "Educação", Anos: 2, BuscaMentoria: true,
			Especialidades: []string{"gestão de sala", "tecnologia educacional"},
			Casos:          []Caso{{Titulo: "Celular disputando atenção na aula", Tema: "gestão de sala"}}},
		{Nome: "Renata", Area: "Engenharia", Anos: 15, OfereceMentoria: true,
			Especialidades: []string{"estruturas", "orçamento de obra"},
			Casos:          []Caso{{Titulo: "Reforço de laje antiga sem interditar", Tema: "estruturas"}}},
		{Nome: "Pedro", Area: "Engenharia", Anos: 5, BuscaMentoria: true,
			Especialidades: []string{"estruturas", "modelagem BIM"},
			Casos:          []Caso{{Titulo: "Compatibilizar BIM com a obra real", Tema: "modelagem BIM"}}},
		{Nome: "Lúcia", Area: "Direito", Anos: 20, OfereceMentoria: true,
			Especialidades: []string{"direito do consumidor", "mediação"},
			Casos:          []Caso{{Titulo: "Mediação em conflito de condomínio", Tema: "mediação", Resolvido: true}}},
		{Nome: "André", Area: "Direito", Anos: 4, BuscaMentoria: true,
			Especialidades: []string{"direito do consumidor"},
			Casos:          []Caso{{Titulo: "Cobrança indevida em massa", Tema: "direito do consumidor"}}},
		{Nome: "Sônia", Area: "Saúde", Anos: 9, OfereceMentoria: true, BuscaMentoria: true,
			Especialidades: []string{"saúde da família", "prontuário eletrônico"},
			Casos:          []Caso{{Titulo: "Prontuário eletrônico lento no posto", Tema: "prontuário eletrônico"}}},
	}}
}

func demo() Resultado {
	r, err := analisar(entradaDemo())
	if err != nil {
		panic(err)
	}
	r.SimulacaoLocal = true
	r.Rotulo = "simulação local offline com profissionais fictícios"
	return r
}
