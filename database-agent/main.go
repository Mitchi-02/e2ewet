package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"process-energy-agent/configs"
	"process-energy-agent/pkg/calculator"
	"process-energy-agent/pkg/command"
	"process-energy-agent/pkg/exporters/otel"
	"process-energy-agent/pkg/parser"
	"syscall"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Printf("Warning: loading .env failed: %v", err)
	}

	appConfig := configs.GetAppConfig()

	if len(appConfig.PIDs) == 0 && len(appConfig.Names) == 0 {
		log.Println("No target PIDs or Names specified")
		return
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	pr := parser.NewPowerMetricsParser(
		appConfig.PIDs,
		appConfig.Names,
	)
	calc := calculator.NewPowerCalculator(
		appConfig.PIDs,
		appConfig.Names,
		appConfig.SampleRate,
	)

	exp := otel.NewOTELExporter(appConfig)

	cmd := command.NewPowerMetricsCommand(
		ctx,
		appConfig.SampleRate,
		appConfig.PIDs,
		appConfig.Names,
		pr,
		calc,
		exp,
	)

	if err := cmd.Execute(); err != nil {
		if err == context.Canceled {
			log.Println("Monitoring stopped by user")
		} else {
			log.Fatalf("Command execution failed: %v", err)
		}
	}
}
