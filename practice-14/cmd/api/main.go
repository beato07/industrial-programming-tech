package main

import (
	"context"
	"log"
	"net/http"

	"example.com/practice-14/internal/config"
	"example.com/practice-14/internal/db"
	httpx "example.com/practice-14/internal/http"
	"example.com/practice-14/internal/repo"
)

func main() {
	cfg := config.Load()

	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg)
	if err != nil {
		log.Fatalf("db init failed: %v", err)
	}
	defer pool.Close()

	notesRepo := repo.NewNotesRepo(pool)
	h := httpx.NewHandler(notesRepo)
	router := httpx.NewRouter(h)

	log.Printf("server started on %s (MaxConns=%d, MinConns=%d)", cfg.HTTPAddr, cfg.DBMaxConns, cfg.DBMinConns)
	log.Fatal(http.ListenAndServe(cfg.HTTPAddr, router))
}
