package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"
	"user-crud/api"
	"user-crud/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if err := run(); err != nil {
		slog.Error("Internal server error", "error", err)
		os.Exit(1)
	}
	slog.Info("Application finished")
}

func run() error {
	db, err := pgxpool.New(
		context.Background(),
		"postgres://admin:admin@localhost:5432/estudos",
	)

	if err != nil {
		panic(err)
	}
	repo := repository.NewStore(db)
	handler := api.NewHandler(repo)

	s := http.Server{
		ReadTimeout:  10 * time.Second,
		IdleTimeout:  time.Minute,
		WriteTimeout: time.Second,
		Addr:         ":3333",
		Handler:      handler,
	}

	if err := s.ListenAndServe(); err != nil {
		return err
	}

	return nil
}
