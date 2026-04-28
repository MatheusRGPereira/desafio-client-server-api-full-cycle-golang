package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	_ "modernc.org/sqlite"
)

const (
	serverAddr         = ":8080"
	externalAPIURL     = "https://economia.awesomeapi.com.br/json/last/USD-BRL"
	externalAPITimeout = 200 * time.Millisecond
	dbTimeout          = 10 * time.Millisecond
)

type awesomeAPIResponse struct {
	USDBRL struct {
		Bid string `json:"bid"`
	} `json:"USDBRL"`
}

type cotacaoResponse struct {
	Bid string `json:"bid"`
}

type server struct {
	db         *sql.DB
	httpClient *http.Client
}

func main() {
	db, err := initDB("cotacoes.db")
	if err != nil {
		log.Fatalf("erro ao iniciar banco: %v", err)
	}
	defer db.Close()

	srv := &server{
		db:         db,
		httpClient: &http.Client{},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/cotacao", srv.handleCotacao)

	log.Printf("servidor iniciado em %s", serverAddr)
	if err := http.ListenAndServe(serverAddr, mux); err != nil {
		log.Fatalf("erro ao iniciar servidor: %v", err)
	}
}

func (s *server) handleCotacao(w http.ResponseWriter, r *http.Request) {
	bid, err := s.fetchCotacao(r.Context())
	if err != nil {
		log.Printf("erro ao consumir API externa: %v", err)
		http.Error(w, "erro ao obter cotacao", http.StatusGatewayTimeout)
		return
	}

	if err := s.saveCotacao(r.Context(), bid); err != nil {
		log.Printf("erro ao salvar cotacao no banco: %v", err)
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(cotacaoResponse{Bid: bid}); err != nil {
		log.Printf("erro ao serializar resposta: %v", err)
	}
}

func (s *server) fetchCotacao(parent context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(parent, externalAPITimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, externalAPIURL, nil)
	if err != nil {
		return "", err
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return "", context.DeadlineExceeded
		}
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", errors.New("status inesperado da API externa")
	}

	var payload awesomeAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", err
	}

	if payload.USDBRL.Bid == "" {
		return "", errors.New("campo bid vazio na resposta da API")
	}

	return payload.USDBRL.Bid, nil
}

func (s *server) saveCotacao(parent context.Context, bid string) error {
	ctx, cancel := context.WithTimeout(parent, dbTimeout)
	defer cancel()

	_, err := s.db.ExecContext(
		ctx,
		"INSERT INTO cotacoes (bid, created_at) VALUES (?, ?)",
		bid,
		time.Now().UTC(),
	)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return context.DeadlineExceeded
		}
		return err
	}

	return nil
}

func initDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	createTableStmt := `
	CREATE TABLE IF NOT EXISTS cotacoes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		bid TEXT NOT NULL,
		created_at DATETIME NOT NULL
	);`

	if _, err := db.Exec(createTableStmt); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}
