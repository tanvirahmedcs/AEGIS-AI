package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tanvirahmedcs/AEGIS-AI/core/api"
	"github.com/tanvirahmedcs/AEGIS-AI/core/auth"
	"github.com/tanvirahmedcs/AEGIS-AI/core/engineadapter"
	"github.com/tanvirahmedcs/AEGIS-AI/core/platform"
	"github.com/tanvirahmedcs/AEGIS-AI/core/store"
	"github.com/tanvirahmedcs/AEGIS-AI/core/tenant"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	address := os.Getenv("AEGIS_LISTEN_ADDR")
	if address == "" {
		address = "127.0.0.1:8080"
	}
	registry := platform.NewRegistry()
	artexURL := os.Getenv("AEGIS_ARTEX_URL")
	if artexURL == "" {
		artexURL = "http://127.0.0.1:8787"
	}
	if adapter, err := engineadapter.NewARTEX(artexURL, nil); err != nil {
		logger.Error("ARTEX adapter configuration invalid", "error", err)
	} else if err := registry.Register(platform.EngineARTEX, adapter); err != nil {
		logger.Error("ARTEX adapter registration failed", "error", err)
	}
	strixBinary := os.Getenv("AEGIS_STRIX_BIN")
	if strixBinary == "" {
		strixBinary = "strix"
	}
	if adapter, err := engineadapter.NewStrix(strixBinary); err != nil {
		logger.Error("Strix adapter configuration invalid", "error", err)
	} else if err := registry.Register(platform.EngineStrix, adapter); err != nil {
		logger.Error("Strix adapter registration failed", "error", err)
	}
	handler := api.NewServer(registry)
	if dsn := os.Getenv("AEGIS_DATABASE_URL"); dsn != "" {
		dbctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		database, err := store.OpenPostgres(dbctx, dsn)
		if err != nil {
			logger.Error("database unavailable", "error", err)
			os.Exit(1)
		}
		defer database.Close()
		if err := database.Migrate(dbctx); err != nil {
			logger.Error("database migrations failed", "error", err)
			os.Exit(1)
		}
		authStore, err := auth.NewPostgresStore(database.DB())
		if err != nil {
			logger.Error("authentication initialization failed", "error", err)
			os.Exit(1)
		}
		authService, err := auth.NewService(authStore, 24*time.Hour)
		if err != nil {
			logger.Error("authentication initialization failed", "error", err)
			os.Exit(1)
		}
		projectStore, err := store.NewProjectStore(database.DB())
		if err != nil {
			logger.Error("project repository initialization failed", "error", err)
			os.Exit(1)
		}
		membershipStore, err := tenant.NewPostgresStore(database.DB())
		if err != nil {
			logger.Error("membership repository initialization failed", "error", err)
			os.Exit(1)
		}
		authorizer, err := tenant.NewAuthorizer(membershipStore)
		if err != nil {
			logger.Error("authorization initialization failed", "error", err)
			os.Exit(1)
		}
		handler = handler.WithAuthentication(authService).WithTenantResources(projectStore, authorizer, database)
		logger.Info("database-backed authentication and tenant project API enabled")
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
