package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/harryemmett/backend-lab/pkg/config"
	"github.com/harryemmett/backend-lab/pkg/db"
	"github.com/harryemmett/backend-lab/pkg/logger"
)

// TODO:
//   - build chi router, mount pkg/metrics middleware
//   - register routes: GET /health, GET /fast, GET /slow, GET /big, GET /metrics
//   - start http.Server with graceful shutdown on SIGINT/SIGTERM
func main() {
	logger := logger.New(config.LoadLogger().LogLevel)
	config, err := config.Load()

	if err != nil {
		exit(err, logger)
	}

	logger.Info("connecting to db")

	connectCtx := context.Background()
	ctx, cancel := context.WithTimeout(connectCtx, 5*time.Second)
	defer cancel()

	pool, err := db.Connect(ctx, config.DBURL)

	if err != nil {
		exit(err, logger)
	}

	defer pool.Close()
	fmt.Println("starting", config.DBURL, config.RedisURL, logger)
}

func exit(err error, logger *slog.Logger) {
	logger.Error(err.Error())
	os.Exit(1)
}
