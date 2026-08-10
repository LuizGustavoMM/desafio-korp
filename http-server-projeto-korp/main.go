package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type ProjetoKorpResponse struct {
	Nome    string `json:"nome"`
	Horario string `json:"horario"`
}

var requisicoesTotal = promauto.NewCounterVec(
	prometheus.CounterOpts{
		Name: "projeto_korp_requisicoes_total",
		Help: "Numero total de requisicoes recebidas no endpoint /projeto-korp, por status HTTP.",
	},
	[]string{"status"},
)

func projetoKorpHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
		return
	}

	resposta := ProjetoKorpResponse{
		Nome:    "Projeto Korp",
		Horario: time.Now().UTC().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(resposta); err != nil {
		log.Printf("erro ao codificar resposta JSON: %v", err)
		requisicoesTotal.WithLabelValues("500").Inc()
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	requisicoesTotal.WithLabelValues("200").Inc()
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func main() {
	http.HandleFunc("/projeto-korp", projetoKorpHandler)
	http.HandleFunc("/health", healthHandler)
	http.Handle("/metrics", promhttp.Handler())

	log.Println("servidor http-server-projeto-korp escutando na porta 8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("falha ao inciar servidor: %v", err)
	}
}
