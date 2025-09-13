package otel

import (
	"bytes"
	"crypto/rand"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"process-energy-agent/configs"
	"process-energy-agent/pkg/common"
	"process-energy-agent/pkg/exporters/otel/internal"
	"strings"
	"time"
)

type OTELExporter struct {
	config configs.AppConfig
	client *http.Client
}

func NewOTELExporter(cfg configs.AppConfig) *OTELExporter {
	return &OTELExporter{
		config: cfg,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (e *OTELExporter) Export(data common.ExportDto) error {
	pidsString := strings.Join(data.PIDs, ",")
	namesString := strings.Join(data.Names, ",")
	powerUnit := "mW"

	span := internal.Span{
		TraceID:           generateTraceID(),
		SpanID:            generateSpanID(),
		Name:              e.config.OTEL.SpanName,
		StartTimeUnixNano: data.StartTime,
		EndTimeUnixNano:   data.EndTime,
		Attributes: []internal.Attribute{
			{Key: "processes.pids", Value: internal.Value{StringValue: &pidsString}},
			{Key: "processes.names", Value: internal.Value{StringValue: &namesString}},
			{Key: "power", Value: internal.Value{DoubleValue: &data.TotalPower}},
			{Key: "power_cpu", Value: internal.Value{DoubleValue: &data.CPUPower}},
			{Key: "power_gpu", Value: internal.Value{DoubleValue: &data.GPUPower}},
			{Key: "sample_rate", Value: internal.Value{StringValue: &data.SampleRate}},
			{Key: "power_unit", Value: internal.Value{StringValue: &powerUnit}},
		},
	}

	exportRequest := internal.OtelBody{
		ResourceSpans: []internal.Trace{
			{
				Resource: internal.Resource{
					Attributes: []internal.Attribute{
						{Key: "service.name", Value: internal.Value{StringValue: &e.config.OTEL.ServiceName}},
						{Key: "service.version", Value: internal.Value{StringValue: &e.config.OTEL.ServiceVersion}},
						{Key: "telemetry.sdk.language", Value: internal.Value{StringValue: &e.config.OTEL.TelemetrySDKLanguage}},
						{Key: "telemetry.sdk.name", Value: internal.Value{StringValue: &e.config.OTEL.TelemetrySDKName}},
						{Key: "telemetry.sdk.version", Value: internal.Value{StringValue: &e.config.OTEL.TelemetrySDKVersion}},
					},
				},
				ScopeSpans: []internal.ScopeSpan{
					{
						Scope: internal.Scope{
							Name:    e.config.OTEL.ScopeName,
							Version: e.config.OTEL.ScopeVersion,
						},
						Spans: []internal.Span{span},
					},
				},
			},
		},
	}

	jsonData, err := json.Marshal(exportRequest)
	if err != nil {
		return fmt.Errorf("failed to marshal traces: %w", err)
	}

	req, err := http.NewRequest("POST", e.config.OTEL.Endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", fmt.Sprintf("%s/%s", e.config.OTEL.TelemetrySDKName, e.config.OTEL.TelemetrySDKVersion))

	resp, err := e.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send traces: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("failed to export traces, status: %s", resp.Status)
	}

	if e.config.OutputFile != "" {
		// Check if file exists and get its size
		fileInfo, err := os.Stat(e.config.OutputFile)
		isNewFile := os.IsNotExist(err) || (err == nil && fileInfo.Size() == 0)

		f, err := os.OpenFile(e.config.OutputFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return fmt.Errorf("failed to open output file: %w", err)
		}
		defer f.Close()

		writer := csv.NewWriter(f)
		defer writer.Flush()

		if isNewFile {
			header := []string{"starttime", "endtime", "cpu_power", "gpu_power", "total_power", "power_unit"}
			if err := writer.Write(header); err != nil {
				return fmt.Errorf("failed to write header to CSV: %w", err)
			}
		}

		record := []string{
			fmt.Sprintf("%d", data.StartTime),
			fmt.Sprintf("%d", data.EndTime),
			fmt.Sprintf("%f", data.CPUPower),
			fmt.Sprintf("%f", data.GPUPower),
			fmt.Sprintf("%f", data.TotalPower),
			powerUnit,
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write record to CSV: %w", err)
		}
	}

	return nil
}

func generateTraceID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func generateSpanID() string {
	bytes := make([]byte, 8)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
