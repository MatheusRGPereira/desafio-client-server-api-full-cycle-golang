package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

const (
	serverURL     = "http://localhost:8080/cotacao"
	clientTimeout = 300 * time.Millisecond
	outputFile    = "cotacao.txt"
)

type cotacaoResponse struct {
	Bid string `json:"bid"`
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), clientTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, serverURL, nil)
	if err != nil {
		log.Fatalf("erro ao criar requisicao: %v", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			log.Printf("timeout ao chamar server: %v", err)
			return
		}
		log.Fatalf("erro ao chamar server: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("server retornou status inesperado: %s", resp.Status)
	}

	var payload cotacaoResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		log.Fatalf("erro ao decodificar resposta: %v", err)
	}

	if payload.Bid == "" {
		log.Fatal("campo bid vazio na resposta do server")
	}

	content := fmt.Sprintf("Dólar: %s", payload.Bid)
	if err := os.WriteFile(outputFile, []byte(content), 0o644); err != nil {
		log.Fatalf("erro ao gravar arquivo %s: %v", outputFile, err)
	}

	log.Printf("cotacao salva em %s", outputFile)
}
