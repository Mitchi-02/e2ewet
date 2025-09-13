package orchestrator

import (
	"core-traceability-server/configs"
	"core-traceability-server/pkg/common"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type FineGrainedOrchestrator struct {
	importer                 common.Importer
	exporter                 common.Exporter
	FrontendMapper           common.FrontendMapper
	backendEnergyCalculator  common.BackendEnergyCalculator
	databaseEnergyCalculator common.DatabaseEnergyCalculator
	appConfig                *configs.AppConfig
}

func NewFineGrainedOrchestrator(
	importer common.Importer,
	exporter common.Exporter,
	FrontendMapper common.FrontendMapper,
	backendEnergyCalculator common.BackendEnergyCalculator,
	databaseEnergyCalculator common.DatabaseEnergyCalculator,
	appConfig *configs.AppConfig,
) *FineGrainedOrchestrator {
	return &FineGrainedOrchestrator{
		importer:                 importer,
		exporter:                 exporter,
		FrontendMapper:           FrontendMapper,
		backendEnergyCalculator:  backendEnergyCalculator,
		databaseEnergyCalculator: databaseEnergyCalculator,
		appConfig:                appConfig,
	}
}

func (o *FineGrainedOrchestrator) Run(w http.ResponseWriter, r *http.Request) {
	traceId := r.PathValue("traceId")

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to read request body: %v", err), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var requestData struct {
		UserID     string   `json:"userId"`
		UserEvents []string `json:"userEvents"`
	}
	if err := json.Unmarshal(body, &requestData); err != nil {
		http.Error(w, fmt.Sprintf("failed to parse request body: %v", err), http.StatusBadRequest)
		return
	}

	userId := common.UserID(requestData.UserID)
	userEvents := requestData.UserEvents

	fmt.Printf("Received request for traceId: %s, userId: %s, userEvents: %v\n", traceId, userId, userEvents)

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

	userInteractionsTraces, err := o.importer.GetUserInteractionsTraces(startTime, endTime, userId, userEvents)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to get interactions traces: %v", err), http.StatusInternalServerError)
		return
	}

	frontendHttpTraces, err := o.importer.GetFrontendHttpTraces(startTime, endTime, userId)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to get frontend HTTP traces: %v", err), http.StatusInternalServerError)
		return
	}

	userEventsStruct := o.FrontendMapper.ComposeTraces(energyTrace, userInteractionsTraces, frontendHttpTraces, endTime)

	backendTraces, databaseTraces, err := o.importer.GetBackendHttpTraces(startTime, endTime, userId)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to get backend traces: %v", err), http.StatusInternalServerError)
		return
	}

	frontendEnergy := o.FrontendMapper.CalculateFrontendEnergyConsumption(energyTrace)

	totalBackendEnergy := 0.0
	startTimes := make([]int64, 0, len(backendTraces))
	backendEnergyValues := make([]float64, 0, len(backendTraces))
	httpMethods := make([]string, 0, len(backendTraces))
	httpUrls := make([]string, 0, len(backendTraces))
	httpRoutes := make([]string, 0, len(backendTraces))
	for _, trace := range backendTraces {
		energy, httpMethod, httpUrl, httpRoute, timestamp := o.backendEnergyCalculator.CalculateEnergyConsumption(trace)
		totalBackendEnergy += energy
		startTimes = append(startTimes, timestamp)
		httpMethods = append(httpMethods, httpMethod)
		httpUrls = append(httpUrls, httpUrl)
		httpRoutes = append(httpRoutes, httpRoute)
		backendEnergyValues = append(backendEnergyValues, energy)
	}

	totalDatabaseEnergy := 0.0
	databaseEnergyValuesPerHttpRequest := make([][]float64, 0, len(backendTraces))
	dbStatementsPerHttpRequest := make([][]string, 0, len(backendTraces))
	dbDatabasesPerHttpRequest := make([][]string, 0, len(backendTraces))
	dbConnectionStringsPerHttpRequest := make([][]string, 0, len(backendTraces))
	dbStartTimesPerHttpRequest := make([][]int64, 0, len(backendTraces))
	dbEndTimesPerHttpRequest := make([][]int64, 0, len(backendTraces))
	for _, trace := range databaseTraces {
		values := make([]float64, 0, len(trace.ScopeSpans[0].Spans))
		dbStatements := make([]string, 0, len(trace.ScopeSpans[0].Spans))
		dbDatabases := make([]string, 0, len(trace.ScopeSpans[0].Spans))
		dbConnectionStrings := make([]string, 0, len(trace.ScopeSpans[0].Spans))
		dbStartTimes := make([]int64, 0, len(trace.ScopeSpans[0].Spans))
		dbEndTimes := make([]int64, 0, len(trace.ScopeSpans[0].Spans))

		for _, span := range trace.ScopeSpans[0].Spans {
			energy, dbStatement, database, connectionString, start, end := o.databaseEnergyCalculator.CalculateEnergyConsumption(span)
			totalDatabaseEnergy += energy
			values = append(values, energy)
			dbStatements = append(dbStatements, dbStatement)
			dbDatabases = append(dbDatabases, database)
			dbConnectionStrings = append(dbConnectionStrings, connectionString)
			dbStartTimes = append(dbStartTimes, start)
			dbEndTimes = append(dbEndTimes, end)
		}
		databaseEnergyValuesPerHttpRequest = append(databaseEnergyValuesPerHttpRequest, values)
		dbStatementsPerHttpRequest = append(dbStatementsPerHttpRequest, dbStatements)
		dbDatabasesPerHttpRequest = append(dbDatabasesPerHttpRequest, dbDatabases)
		dbConnectionStringsPerHttpRequest = append(dbConnectionStringsPerHttpRequest, dbConnectionStrings)
		dbStartTimesPerHttpRequest = append(dbStartTimesPerHttpRequest, dbStartTimes)
		dbEndTimesPerHttpRequest = append(dbEndTimesPerHttpRequest, dbEndTimes)
	}

	startFrom := 0
	for i := range userEventsStruct {
		userEventBackendEnergy := 0.0
		userEventDbEnergy := 0.0
		for j := range userEventsStruct[i].HTTPRequests {
			httpRequestBackendEnergy := 0.0
			for k := startFrom; k < len(backendTraces); k++ {
				if startTimes[k] >= userEventsStruct[i].HTTPRequests[j].StartTime && httpMethods[k] == userEventsStruct[i].HTTPRequests[j].Method && strings.HasSuffix(userEventsStruct[i].HTTPRequests[j].URL, httpUrls[k]) {
					userEventsStruct[i].HTTPRequests[j].Backend.Route = httpRoutes[k]
					userEventsStruct[i].HTTPRequests[j].Backend.Energy.Backend = backendEnergyValues[k]
					userEventBackendEnergy += backendEnergyValues[k]
					for m := range databaseEnergyValuesPerHttpRequest[k] {
						httpRequestBackendEnergy += databaseEnergyValuesPerHttpRequest[k][m]
						userEventDbEnergy += databaseEnergyValuesPerHttpRequest[k][m]
						userEventsStruct[i].HTTPRequests[j].Backend.DatabaseQueries = append(userEventsStruct[i].HTTPRequests[j].Backend.DatabaseQueries, common.DatabaseQuery{
							Statement:        dbStatementsPerHttpRequest[k][m],
							Database:         dbDatabasesPerHttpRequest[k][m],
							ConnectionString: dbConnectionStringsPerHttpRequest[k][m],
							StartTime:        dbStartTimesPerHttpRequest[k][m],
							EndTime:          dbEndTimesPerHttpRequest[k][m],
							Energy:           databaseEnergyValuesPerHttpRequest[k][m],
						})
					}
					startFrom = k + 1
					break
				}
			}
			userEventsStruct[i].HTTPRequests[j].Backend.Energy.Database = httpRequestBackendEnergy
			userEventsStruct[i].HTTPRequests[j].Backend.Energy.Total = httpRequestBackendEnergy + userEventsStruct[i].HTTPRequests[j].Backend.Energy.Backend
		}
		userEventsStruct[i].Energy.Backend = userEventBackendEnergy
		userEventsStruct[i].Energy.Database = userEventDbEnergy
		userEventsStruct[i].Energy.Total = userEventsStruct[i].Energy.Frontend + userEventBackendEnergy + userEventDbEnergy
	}

	totalEnergy := frontendEnergy + totalBackendEnergy + totalDatabaseEnergy

	otelTrace := o.buildTrace(
		startTime,
		endTime,
		totalEnergy,
		frontendEnergy,
		totalBackendEnergy,
		totalDatabaseEnergy,
		userId,
		userEventsStruct,
	)

	err = o.exporter.SaveEnrichedTrace(otelTrace)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to save enriched trace: %v", err), http.StatusInternalServerError)
		return
	}

	response := common.FineGrainedResponse{
		Type:    "fine-grained",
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
		UserEvents: userEventsStruct,
	}

	//json marshal print response
	jsonData, _ := json.Marshal(response)
	fmt.Println(string(jsonData))

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (o *FineGrainedOrchestrator) buildTrace(
	startTime int64,
	endTime int64,
	totalEnergy float64,
	frontendEnergy float64,
	totalBackendEnergy float64,
	totalDatabaseEnergy float64,
	userId common.UserID,
	userEvents []common.UserEvent,
) common.Trace {
	resource := common.Resource{
		Attributes: []common.Attribute{
			{Key: "service.name", Value: common.Value{StringValue: &o.appConfig.OTEL.ServiceName}},
			{Key: "service.version", Value: common.Value{StringValue: &o.appConfig.OTEL.ServiceVersion}},
			{Key: "telemetry.sdk.language", Value: common.Value{StringValue: &o.appConfig.OTEL.TelemetrySDKLanguage}},
			{Key: "telemetry.sdk.name", Value: common.Value{StringValue: &o.appConfig.OTEL.TelemetrySDKName}},
			{Key: "telemetry.sdk.version", Value: common.Value{StringValue: &o.appConfig.OTEL.TelemetrySDKVersion}},
		},
	}
	scope := common.Scope{
		Name:    o.appConfig.OTEL.ScopeName,
		Version: o.appConfig.OTEL.ScopeVersion,
	}
	traceId := common.GenerateTraceID()
	rootSpanId := common.GenerateSpanID()
	spans := []common.Span{
		{
			TraceID:           traceId,
			SpanID:            rootSpanId,
			Name:              o.appConfig.OTEL.SpanName,
			StartTimeUnixNano: startTime,
			EndTimeUnixNano:   endTime,
			Attributes: []common.Attribute{
				{Key: "traceability.type", Value: common.Value{StringValue: common.StringPtr("fine-grained")}},
				{Key: "energy.total", Value: common.Value{DoubleValue: &totalEnergy}},
				{Key: "energy.frontend", Value: common.Value{DoubleValue: &frontendEnergy}},
				{Key: "energy.backend", Value: common.Value{DoubleValue: &totalBackendEnergy}},
				{Key: "energy.database", Value: common.Value{DoubleValue: &totalDatabaseEnergy}},
				{Key: "energy.unit", Value: common.Value{StringValue: common.StringPtr("kWh")}},
				{Key: "userId", Value: common.Value{StringValue: common.StringPtr(string(userId))}},
			},
		},
	}

	for i := range userEvents {
		userEventSpanId := common.GenerateSpanID()
		userEvents[i].SpanID = userEventSpanId
		userEvent := &userEvents[i]
		userEventSpan := common.Span{
			TraceID:           traceId,
			ParentSpanID:      rootSpanId,
			SpanID:            userEventSpanId,
			Name:              o.appConfig.OTEL.SpanName,
			StartTimeUnixNano: userEvent.Timestamp,
			Attributes: []common.Attribute{
				{Key: "event.type", Value: common.Value{StringValue: common.StringPtr(userEvent.EventType)}},
				{Key: "event.target", Value: common.Value{StringValue: common.StringPtr(userEvent.Target)}},
				{Key: "energy.total", Value: common.Value{DoubleValue: &userEvent.Energy.Total}},
				{Key: "energy.frontend", Value: common.Value{DoubleValue: &userEvent.Energy.Frontend}},
				{Key: "energy.backend", Value: common.Value{DoubleValue: &userEvent.Energy.Backend}},
				{Key: "energy.database", Value: common.Value{DoubleValue: &userEvent.Energy.Database}},
				{Key: "energy.unit", Value: common.Value{StringValue: common.StringPtr("kWh")}},
			},
		}

		for j := range userEvent.HTTPRequests {
			if j == len(userEvent.HTTPRequests)-1 {
				userEventSpan.EndTimeUnixNano = userEvent.HTTPRequests[j].EndTime
			}

			httpSpanId := common.GenerateSpanID()
			userEvent.HTTPRequests[j].SpanID = httpSpanId
			httpReq := &userEvent.HTTPRequests[j]
			httpSpan := common.Span{
				TraceID:           traceId,
				ParentSpanID:      userEventSpanId,
				SpanID:            httpSpanId,
				Name:              o.appConfig.OTEL.SpanName,
				StartTimeUnixNano: httpReq.StartTime,
				EndTimeUnixNano:   httpReq.EndTime,
				Attributes: []common.Attribute{
					{Key: "http.method", Value: common.Value{StringValue: common.StringPtr(httpReq.Method)}},
					{Key: "http.url", Value: common.Value{StringValue: common.StringPtr(httpReq.URL)}},
					{Key: "http.route", Value: common.Value{StringValue: common.StringPtr(httpReq.Backend.Route)}},
					{Key: "energy.total", Value: common.Value{DoubleValue: &httpReq.Backend.Energy.Total}},
					{Key: "energy.backend", Value: common.Value{DoubleValue: &httpReq.Backend.Energy.Backend}},
					{Key: "energy.database", Value: common.Value{DoubleValue: &httpReq.Backend.Energy.Database}},
					{Key: "energy.unit", Value: common.Value{StringValue: common.StringPtr("kWh")}},
				},
			}
			for k := range httpReq.Backend.DatabaseQueries {
				dbSpanId := common.GenerateSpanID()
				httpReq.Backend.DatabaseQueries[k].SpanID = dbSpanId
				dbQuery := &httpReq.Backend.DatabaseQueries[k]
				dbSpan := common.Span{
					TraceID:           traceId,
					ParentSpanID:      httpSpanId,
					SpanID:            dbSpanId,
					Name:              o.appConfig.OTEL.SpanName,
					StartTimeUnixNano: dbQuery.StartTime,
					EndTimeUnixNano:   dbQuery.EndTime,
					Attributes: []common.Attribute{
						{Key: "db.statement", Value: common.Value{StringValue: common.StringPtr(dbQuery.Statement)}},
						{Key: "db.database", Value: common.Value{StringValue: common.StringPtr(dbQuery.Database)}},
						{Key: "db.connection", Value: common.Value{StringValue: common.StringPtr(dbQuery.ConnectionString)}},
						{Key: "energy.total", Value: common.Value{DoubleValue: &dbQuery.Energy}},
						{Key: "energy.unit", Value: common.Value{StringValue: common.StringPtr("kWh")}},
					},
				}
				spans = append(spans, dbSpan)
			}

			spans = append(spans, httpSpan)
		}

		spans = append(spans, userEventSpan)
	}

	return common.Trace{
		Resource: resource,
		ScopeSpans: []common.ScopeSpan{
			{
				Scope: scope,
				Spans: spans,
			},
		},
	}
}
