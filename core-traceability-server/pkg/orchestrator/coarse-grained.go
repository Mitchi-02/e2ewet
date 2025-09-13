package orchestrator

import (
	"core-traceability-server/configs"
	"core-traceability-server/pkg/common"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type CoarseGrainedOrchestrator struct {
	importer                 common.Importer
	exporter                 common.Exporter
	FrontendMapper           common.FrontendMapper
	backendEnergyCalculator  common.BackendEnergyCalculator
	databaseEnergyCalculator common.DatabaseEnergyCalculator
	appConfig                *configs.AppConfig
}

func NewCoarseGrainedOrchestrator(
	importer common.Importer,
	exporter common.Exporter,
	FrontendMapper common.FrontendMapper,
	backendEnergyCalculator common.BackendEnergyCalculator,
	databaseEnergyCalculator common.DatabaseEnergyCalculator,
	appConfig *configs.AppConfig,
) *CoarseGrainedOrchestrator {
	return &CoarseGrainedOrchestrator{
		importer:                 importer,
		exporter:                 exporter,
		FrontendMapper:           FrontendMapper,
		backendEnergyCalculator:  backendEnergyCalculator,
		databaseEnergyCalculator: databaseEnergyCalculator,
		appConfig:                appConfig,
	}
}

func (o *CoarseGrainedOrchestrator) Run(w http.ResponseWriter, r *http.Request) {
	traceId := r.PathValue("traceId")

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to read request body: %v", err), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var requestData struct {
		UserID string `json:"userId"`
	}
	if err := json.Unmarshal(body, &requestData); err != nil {
		http.Error(w, fmt.Sprintf("failed to parse request body: %v", err), http.StatusBadRequest)
		return
	}

	userId := common.UserID(requestData.UserID)

	fmt.Printf("Received request for traceId: %s, userId: %s\n", traceId, userId)

	//in case trace is not saved yet, we try 10 times
	var energyTrace common.Trace
	for attempt := 1; attempt <= 10; attempt++ {
		energyTrace, err = o.importer.GetFrontendEnergyTrace(traceId)
		if err == nil {
			break
		}
		fmt.Printf("Attempt %d failed to get energy trace: %v\n", attempt, err)
		if attempt < 10 {
			time.Sleep(2 * time.Second)
		}
	}

	if err != nil {
		http.Error(w, fmt.Sprintf("failed to get energy trace after 10 attempts: %v", err), http.StatusInternalServerError)
		return
	}

	startTime := energyTrace.ScopeSpans[0].Spans[0].StartTimeUnixNano
	endTime := energyTrace.ScopeSpans[0].Spans[len(energyTrace.ScopeSpans[0].Spans)-1].StartTimeUnixNano

	backendTraces, databaseTraces, err := o.importer.GetBackendHttpTraces(startTime, endTime, userId)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to get backend traces: %v", err), http.StatusInternalServerError)
		return
	}

	totalBackendEnergy := 0.0
	for _, trace := range backendTraces {
		energy, _, _, _, _ := o.backendEnergyCalculator.CalculateEnergyConsumption(trace)
		totalBackendEnergy += energy
	}

	totalDatabaseEnergy := 0.0
	for _, trace := range databaseTraces {
		for _, span := range trace.ScopeSpans[0].Spans {
			energy, _, _, _, _, _ := o.databaseEnergyCalculator.CalculateEnergyConsumption(span)
			totalDatabaseEnergy += energy
		}
	}

	frontendEnergy := o.FrontendMapper.CalculateFrontendEnergyConsumption(energyTrace)

	totalEnergy := frontendEnergy + totalBackendEnergy + totalDatabaseEnergy

	otelTrace := o.buildTrace(
		startTime,
		endTime,
		totalEnergy,
		frontendEnergy,
		totalBackendEnergy,
		totalDatabaseEnergy,
		userId,
	)

	err = o.exporter.SaveEnrichedTrace(otelTrace)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to save enriched trace: %v", err), http.StatusInternalServerError)
		return
	}

	response := common.CoarseGrainedResponse{
		Type:    "coarse-grained",
		TraceID: otelTrace.ScopeSpans[0].Spans[0].TraceID,
		Duration: common.Duration{
			StartTime: startTime,
			EndTime:   endTime,
		},
		Energy: common.EnergyBreakdown{
			Total:    totalEnergy,
			Frontend: frontendEnergy,
			Backend:  totalBackendEnergy,
			Database: totalDatabaseEnergy,
		},
	}

	//json marshal print response
	jsonData, _ := json.Marshal(response)
	fmt.Println(string(jsonData))

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (o *CoarseGrainedOrchestrator) buildTrace(
	startTime int64,
	endTime int64,
	totalEnergy float64,
	frontendEnergy float64,
	totalBackendEnergy float64,
	totalDatabaseEnergy float64,
	userId common.UserID,
) common.Trace {
	return common.Trace{
		Resource: common.Resource{
			Attributes: []common.Attribute{
				{Key: "service.name", Value: common.Value{StringValue: &o.appConfig.OTEL.ServiceName}},
				{Key: "service.version", Value: common.Value{StringValue: &o.appConfig.OTEL.ServiceVersion}},
				{Key: "telemetry.sdk.language", Value: common.Value{StringValue: &o.appConfig.OTEL.TelemetrySDKLanguage}},
				{Key: "telemetry.sdk.name", Value: common.Value{StringValue: &o.appConfig.OTEL.TelemetrySDKName}},
				{Key: "telemetry.sdk.version", Value: common.Value{StringValue: &o.appConfig.OTEL.TelemetrySDKVersion}},
			},
		},
		ScopeSpans: []common.ScopeSpan{
			{
				Scope: common.Scope{
					Name:    o.appConfig.OTEL.ScopeName,
					Version: o.appConfig.OTEL.ScopeVersion,
				},
				Spans: []common.Span{
					{
						TraceID:           common.GenerateTraceID(),
						SpanID:            common.GenerateSpanID(),
						Name:              o.appConfig.OTEL.SpanName,
						StartTimeUnixNano: startTime,
						EndTimeUnixNano:   endTime,
						Attributes: []common.Attribute{
							{Key: "traceability.type", Value: common.Value{StringValue: common.StringPtr("coarse-grained")}},
							{Key: "energy.total", Value: common.Value{DoubleValue: &totalEnergy}},
							{Key: "energy.frontend", Value: common.Value{DoubleValue: &frontendEnergy}},
							{Key: "energy.backend", Value: common.Value{DoubleValue: &totalBackendEnergy}},
							{Key: "energy.database", Value: common.Value{DoubleValue: &totalDatabaseEnergy}},
							{Key: "energy.unit", Value: common.Value{StringValue: common.StringPtr("kWh")}},
							{Key: "userId", Value: common.Value{StringValue: common.StringPtr(string(userId))}},
						},
					},
				},
			},
		},
	}
}
