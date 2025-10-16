package main

import (
	"context"
	"fmt"

	"github.com/knipers/cli-stress-test/internal/config"
	"github.com/knipers/cli-stress-test/internal/logger"
	"github.com/knipers/cli-stress-test/internal/progress"
	"github.com/knipers/cli-stress-test/internal/report"
	"github.com/knipers/cli-stress-test/internal/worker"
)

func main() {
	log := logger.Default()

	cfg, err := config.Load()
	if err != nil {
		log.Error("Failed to load configuration: %v", err)
		return
	}

	log.Info("Starting stress test")
	log.Info("Target URL: %s", cfg.URL)
	log.Info("Total requests: %d", cfg.Requests)
	log.Info("Concurrency: %d", cfg.Concurrency)
	fmt.Println()

	// Criar progress bar
	bar := progress.New(cfg.Requests)

	// Executar teste com progress callback
	runner := worker.NewRunner(*cfg)
	results := runner.RunTestWithProgress(context.Background(), bar.Update)

	// Finalizar progress bar
	bar.Finish()
	fmt.Println()

	// Imprimir relatório
	report.Print(results)

	log.Info("Stress test completed successfully")
}
