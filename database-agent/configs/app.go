package configs

import (
	"process-energy-agent/configs/internal"
)

type OTELConfig struct {
	Endpoint             string
	ServiceName          string
	ServiceVersion       string
	TelemetrySDKLanguage string
	TelemetrySDKName     string
	TelemetrySDKVersion  string
	ScopeName            string
	ScopeVersion         string
	SpanName             string
}

type AppConfig struct {
	SampleRate string //in ms
	PIDs       []string
	Names      []string
	OutputFile string
	OTEL       OTELConfig
}

func GetAppConfig() AppConfig {
	return AppConfig{
		SampleRate: internal.GetEnv("POWERMETRICS_SAMPLE_RATE", "1000"),
		PIDs:       internal.GetEnvAsArray("POWERMETRICS_TARGET_PIDS", []string{}),
		Names:      internal.GetEnvAsArray("POWERMETRICS_TARGET_NAMES", []string{}),
		OutputFile: internal.GetEnv("POWERMETRICS_OUTPUT_FILE", ""),
		OTEL: OTELConfig{
			Endpoint:             internal.GetEnv("OTEL_ENDPOINT", "http://localhost:4318/v1/traces"),
			ServiceName:          internal.GetEnv("OTEL_SERVICE_NAME", "green-it-process"),
			ServiceVersion:       internal.GetEnv("OTEL_SERVICE_VERSION", "1.0.0"),
			TelemetrySDKLanguage: internal.GetEnv("OTEL_TELEMETRY_SDK_LANGUAGE", "go"),
			TelemetrySDKName:     internal.GetEnv("OTEL_TELEMETRY_SDK_NAME", "process-energy-agent"),
			TelemetrySDKVersion:  internal.GetEnv("OTEL_TELEMETRY_SDK_VERSION", "1.0.0"),
			ScopeName:            internal.GetEnv("OTEL_SCOPE_NAME", "process-energy-agent"),
			ScopeVersion:         internal.GetEnv("OTEL_SCOPE_VERSION", "1.0.0"),
			SpanName:             internal.GetEnv("OTEL_SPAN_NAME", "process-energy"),
		},
	}
}
