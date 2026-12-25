package main

import (
	"database/sql"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"practice-16/internal/db"
	"practice-16/internal/httpapi"
	"practice-16/internal/repo"
	"practice-16/internal/service"
)

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "postgres://test:test@localhost:54321/notes_test?sslmode=disable"
	}
	dbx, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer dbx.Close()

	db.MustApplyMigrations(dbx)

	r := gin.Default()
	svc := service.Service{Notes: repo.NoteRepo{DB: dbx}}
	httpapi.Router{Svc: &svc}.Register(r)

	log.Println("Listening on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
