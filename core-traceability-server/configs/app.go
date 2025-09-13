package configs

import (
	"core-traceability-server/configs/internal"
)

type OTELConfig struct {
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
	Port    string
	Storage string
	OTEL    OTELConfig
}

func GetAppConfig() AppConfig {
	return AppConfig{
		Port:    internal.GetEnv("APP_PORT", "8080"),
		Storage: internal.GetEnv("STORAGE", "elasticsearch"),
		OTEL: OTELConfig{
			ServiceName:          internal.GetEnv("OTEL_SERVICE_NAME", "energy-traceability-system"),
			ServiceVersion:       internal.GetEnv("OTEL_SERVICE_VERSION", "1.0.0"),
			TelemetrySDKLanguage: internal.GetEnv("OTEL_TELEMETRY_SDK_LANGUAGE", "go"),
			TelemetrySDKName:     internal.GetEnv("OTEL_TELEMETRY_SDK_NAME", "energy-traceability-system"),
			TelemetrySDKVersion:  internal.GetEnv("OTEL_TELEMETRY_SDK_VERSION", "1.0.0"),
			ScopeName:            internal.GetEnv("OTEL_SCOPE_NAME", "energy-traceability-system"),
			ScopeVersion:         internal.GetEnv("OTEL_SCOPE_VERSION", "1.0.0"),
			SpanName:             internal.GetEnv("OTEL_SPAN_NAME", "energy-traceability-span"),
		},
	}
}
