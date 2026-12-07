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

	"github.com/go-chi/chi/v5"
	"github.com/harryemmett/backend-lab/pkg/config"
	"github.com/harryemmett/backend-lab/pkg/db"
	"github.com/harryemmett/backend-lab/pkg/logger"
	"github.com/harryemmett/backend-lab/pkg/metrics"
	"github.com/harryemmett/backend-lab/services/api/handlers"
)

func main() {
	logger := logger.New(config.LoadLogger().LogLevel)
	config, err := config.Load()

	if err != nil {
		exit(err, logger)
	}

	logger.Info("connecting to db")

	connectCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := db.Connect(connectCtx, config.DBURL)

	if err != nil {
		exit(err, logger)
	}

	defer pool.Close()

	router := chi.NewRouter()

	router.Use(metrics.Middleware)
	router.Get("/metrics", metrics.Handler().ServeHTTP)
	router.Get("/health", handlers.Health)
	router.Get("/slow", handlers.Slow)
	router.Get("/fast", handlers.Fast)
	router.Get("/big", handlers.BigBody)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("starting server", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			exit(err, logger)
		}
	}()

	<-signalCtx.Done()
	logger.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error(err.Error())
	}
}

func exit(err error, logger *slog.Logger) {
	logger.Error(err.Error())
	os.Exit(1)
}
