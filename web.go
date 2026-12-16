package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func escreverJSON(w http.ResponseWriter, codigo int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(valor)
}

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			escreverJSON(w, http.StatusNotFound, map[string]string{"erro": "rota não encontrada"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pagina)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{
			"ok": true, "agente": "ara275", "porta": portaPadrao,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, demo())
	})
	mux.HandleFunc("/api/rede", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, http.StatusNotFound, map[string]string{"erro": "rota não encontrada"})
			return
		}
		var entrada Entrada
		if err := json.NewDecoder(r.Body).Decode(&entrada); err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "JSON inválido: " + err.Error()})
			return
		}
		resultado, err := analisar(entrada)
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, resultado)
	})
	return mux
}

func servir(porta int) error {
	fmt.Printf("ARA 275 Profissões em Rede em http://127.0.0.1:%d (Ctrl+C para parar)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), rotas())
}
