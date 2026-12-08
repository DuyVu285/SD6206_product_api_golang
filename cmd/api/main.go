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

	"github.com/DuyVu285/SD6206_product_api_golang/internal/config"
	"github.com/DuyVu285/SD6206_product_api_golang/internal/handlers"
	"github.com/DuyVu285/SD6206_product_api_golang/internal/repositories"
	"github.com/DuyVu285/SD6206_product_api_golang/internal/routes"
	"github.com/DuyVu285/SD6206_product_api_golang/internal/services"
	"github.com/jackc/pgx/v5/pgxpool"
)

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	poolConfig, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	poolConfig.MaxConns = 10

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		return err
	}

	repository := repositories.NewPostgresProductRepository(pool)
	service := services.NewProductService(repository)
	handler := handlers.NewProductHandler(service)
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           routes.New(handler),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("product API started", "address", server.Addr)
		errCh <- server.ListenAndServe()
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	select {
	case <-signals:
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		return server.Shutdown(shutdownCtx)
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func main() {
	if err := run(); err != nil {
		slog.Error("product API stopped", "error", err)
		os.Exit(1)
	}
}
