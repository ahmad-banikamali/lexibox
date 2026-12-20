package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"lexibox/internal/collection"
	"log"
	"net/http"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	dsn := "postgres://app:secret@localhost:5432/lexibox?sslmode=disable"
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	hc := HealthCheck{
		db: db,
	}

	repository := collection.NewRepository(db)
	service := collection.NewService(repository)
	ch := collection.NewHandler(service)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", hc.healthCheck)
	mux.HandleFunc("POST /collections", ch.Create)
	mux.HandleFunc("GET /collections", ch.List)
	mux.HandleFunc("GET /collections/{id}", ch.GetByID)
	mux.HandleFunc("PATCH /collections/{id}", ch.Update)
	mux.HandleFunc("DELETE /collections/{id}", ch.Delete)

	server := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}

}

type HealthCheck struct {
	db *sql.DB
}

func (h *HealthCheck) healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	err := h.db.PingContext(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}

	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(map[string]any{"status": "ok"})
	if err != nil {
		log.Printf(err.Error())
	}
}
