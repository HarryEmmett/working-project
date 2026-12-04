package main

import (
	"context"
	"fmt"
	"os"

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
		logger.Error(err.Error())
		os.Exit(1)
	}

	ctx := context.Background()
	logger.Info("connecting to db")

	pool, err := db.Connect(ctx, config.DBURL)

	if err != nil {
		defer pool.Close()
	}

	fmt.Println("starting", config.DBURL, config.RedisURL, logger)
}
