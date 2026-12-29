package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tanvirahmedcs/AEGIS-AI/core/api"
	"github.com/tanvirahmedcs/AEGIS-AI/core/auth"
	"github.com/tanvirahmedcs/AEGIS-AI/core/store"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/tanvirahmedcs/AEGIS-AI/core/platform"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	address := os.Getenv("AEGIS_LISTEN_ADDR")
	if address == "" {
		address = "127.0.0.1:8080"
	}
	registry := platform.NewRegistry()
	handler := api.NewServer(registry)
	var database *sql.DB
	if dsn := os.Getenv("AEGIS_DATABASE_URL"); dsn != "" {
		var err error
		database, err = sql.Open("pgx", dsn)
		if err != nil { logger.Error("database configuration failed", "error", err); os.Exit(1) }
		defer database.Close()
		database.SetMaxOpenConns(20)
		database.SetMaxIdleConns(5)
		database.SetConnMaxLifetime(30*time.Minute)
		dbctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := database.PingContext(dbctx); err != nil { logger.Error("database unavailable", "error", err); os.Exit(1) }
		migrator, err := store.NewPostgresStore(database)
		if err != nil { logger.Error("database initialization failed", "error", err); os.Exit(1) }
		if err := migrator.Migrate(dbctx); err != nil { logger.Error("database migrations failed", "error", err); os.Exit(1) }
		authStore, err := auth.NewPostgresStore(database)
		if err != nil { logger.Error("authentication initialization failed", "error", err); os.Exit(1) }
		authService, err := auth.NewService(authStore, 24*time.Hour)
		if err != nil { logger.Error("authentication initialization failed", "error", err); os.Exit(1) }
		handler = handler.WithAuthentication(authService)
		logger.Info("database-backed authentication enabled")
	} else {
		logger.Warn("AEGIS_DATABASE_URL is unset; authentication endpoints are disabled")
	}
	server := &http.Server{
		Addr:              address,
		Handler:           handler.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("graceful shutdown failed", "error", err)
		}
	}()
	logger.Info("AEGIS API starting", "address", address, "mode", "foundation")
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("AEGIS API stopped", "error", err)
		os.Exit(1)
	}
}
