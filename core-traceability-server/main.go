package main

import (
	"core-traceability-server/configs"
	"core-traceability-server/docs"
	backendenergycalculator "core-traceability-server/pkg/backend-energy-calculator"
	"core-traceability-server/pkg/common"
	databaseenergycalculator "core-traceability-server/pkg/database-energy-calculator"
	elasticsearchexporters "core-traceability-server/pkg/exporters/elasticsearch"
	jaegerexporters "core-traceability-server/pkg/exporters/jaeger"
	FrontendMapper "core-traceability-server/pkg/frontend-mapper"
	"core-traceability-server/pkg/http/middlewares"
	elasticsearchimporters "core-traceability-server/pkg/importers/elasticsearch"
	jaegerimporters "core-traceability-server/pkg/importers/jaeger"
	"core-traceability-server/pkg/orchestrator"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		if !os.IsNotExist(err) {
			log.Printf("Warning: loading .env failed: %v", err)
		}
	}

	appConfig := configs.GetAppConfig()

	var importer common.Importer
	var exporter common.Exporter

	switch appConfig.Storage {
	case "jaeger":
		jaegerConfig := configs.GetJaegerConfig()
		importer = jaegerimporters.NewJaegerImporter(&jaegerConfig)
		exporter = jaegerexporters.NewJaegerExporter(&jaegerConfig)
	default:
		elasticsearchConfig := configs.GetElasticConfig()
		importer = elasticsearchimporters.NewElasticsearchImporter(&elasticsearchConfig)
		exporter = elasticsearchexporters.NewElasticsearchExporter(&elasticsearchConfig)
	}

	databaseEnergyCalculator := databaseenergycalculator.NewDatabaseEnergyCalculator(importer)
	backendEnergyCalculator := backendenergycalculator.NewBackendEnergyCalculator()
	FrontendMapper := FrontendMapper.NewFrontendMapper()

	coarseGrainedOrchestrator := orchestrator.NewCoarseGrainedOrchestrator(
		importer,
		exporter,
		FrontendMapper,
		backendEnergyCalculator,
		databaseEnergyCalculator,
		&appConfig,
	)
	fineGrainedOrchestrator := orchestrator.NewFineGrainedOrchestrator(
		importer,
		exporter,
		FrontendMapper,
		backendEnergyCalculator,
		databaseEnergyCalculator,
		&appConfig,
	)

	mainRouter := http.NewServeMux()

	mainRouter.HandleFunc("POST /coarse-grained/{traceId}", coarseGrainedOrchestrator.Run)
	mainRouter.HandleFunc("POST /fine-grained/{traceId}", fineGrainedOrchestrator.Run)

	// API Documentation routes
	mainRouter.HandleFunc("GET /api-docs", docs.ServeSwaggerUI)
	mainRouter.HandleFunc("GET /api-docs/swagger.yaml", docs.ServeSwaggerYAML)

	rootRouter := middlewares.CORSMiddleware(middlewares.JsonMiddleware(mainRouter))

	fmt.Printf("Server starting on port %s with storage: %s\n", appConfig.Port, appConfig.Storage)
	log.Fatal(http.ListenAndServe(":"+appConfig.Port, rootRouter))
}
