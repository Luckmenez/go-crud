package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"
	"user-crud/api"
)

func main() {
	if err := run(); err != nil {
		slog.Error("Internal server error", "error", err)
		os.Exit(1)
	}
	slog.Info("Application finished")
}

func run() error {
	db := make(map[string]api.User)
	handler := api.NewHandler(db)

	s := http.Server{
		ReadTimeout: 10 * time.Second,
		IdleTimeout: time.Minute,
		WriteTimeout: time.Second,
		Addr: ":3333",
		Handler: handler,
	}

	if err := s.ListenAndServe(); err != nil {
		return  err
	}

	return nil
}