package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"

	"lexify-api/internal/config"
	"lexify-api/internal/httpapi"
	"lexify-api/internal/store"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

// run, hatayı döndürür; main sadece çıkış kodunu belirler.
// (os.Exit defer'ları atlar, o yüzden işi run'da yapıyoruz.)
func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if err := store.Migrate(cfg.DatabaseURL); err != nil {
		return err
	}

	ctx := context.Background()
	db, err := store.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: httpapi.NewRouter(db),
	}

	slog.Info("lexify-api listening", "port", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
