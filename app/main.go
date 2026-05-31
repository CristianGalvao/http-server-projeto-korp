package main

import (
    "encoding/json"
    "net/http"
	"github.com/prometheus/client_golang/prometheus/promhttp"
    "time"
)

type Resposta struct {
    Nome    string `json:"nome"`
    Horario string `json:"horario"`
}

func handler(w http.ResponseWriter, r *http.Request) {
    loc, err := time.LoadLocation("America/Sao_Paulo")
    if err != nil {
        loc = time.UTC
    }
    
    horario := time.Now().In(loc).Format(time.RFC3339)

    dados := Resposta{
        Nome:    "Projeto Korp",
        Horario: horario,
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(dados)
}

func main() {
    http.HandleFunc("/projeto-korp", handler)
	http.Handle("/metrics", promhttp.Handler())
    http.ListenAndServe(":8080", nil)
}