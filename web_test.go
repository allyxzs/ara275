package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServidor(t *testing.T) {
	servidor := httptest.NewServer(rotas())
	defer servidor.Close()

	resp, err := http.Get(servidor.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["ok"] != true || health["agente"] != "ara275" || health["porta"] != float64(2750) {
		t.Fatalf("health inesperado: %v", health)
	}

	resp, err = http.Get(servidor.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var d Resultado
	_ = json.NewDecoder(resp.Body).Decode(&d)
	resp.Body.Close()
	if d.TotalProfiss != 9 {
		t.Fatalf("demo inesperada: %+v", d)
	}

	resp, err = http.Get(servidor.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	corpo := make([]byte, 65536)
	n, _ := resp.Body.Read(corpo)
	resp.Body.Close()
	if !strings.Contains(string(corpo[:n]), "Profissões") {
		t.Fatal("página não contém o título")
	}

	resp, err = http.Post(servidor.URL+"/api/rede", "application/json",
		strings.NewReader(`{"profissionais":[{"nome":"Ana","area":"Saúde","anos":12,"oferece_mentoria":true,"especialidades":["triagem"]},{"nome":"Bruno","area":"Saúde","anos":2,"busca_mentoria":true,"especialidades":["triagem"]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	var r Resultado
	_ = json.NewDecoder(resp.Body).Decode(&r)
	resp.Body.Close()
	if len(r.Mentorias) != 1 {
		t.Fatalf("POST deveria casar 1 mentoria: %+v", r)
	}

	resp, err = http.Post(servidor.URL+"/api/rede", "application/json",
		strings.NewReader(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("POST inválido deveria ser 400, foi %d", resp.StatusCode)
	}
}
