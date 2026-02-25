package main

import (
	"os"
	"time"

	"github.com/P1llus/genlog"
	"github.com/P1llus/genlog/pkg/config"
	"go.uber.org/zap"

	"logs-generator/internal/funcs"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "internal/config.yaml"
	}

	for {
		cfg, err := config.LoadFromFile(configPath)
		if err != nil {
			logger.Fatal("Failed to load config", zap.Error(err))
		}
		cfg.CustomFunctions = funcs.CustomFunctions()

		gen, err := genlog.New(cfg)
		if err != nil {
			logger.Fatal("Failed to create generator", zap.Error(err))
		}
		if err := gen.Start(); err != nil {
			logger.Fatal("Failed to run generator", zap.Error(err))
		}

		gen.Wait()
		gen.Stop()

		time.Sleep(5 * time.Second)
	}
}
