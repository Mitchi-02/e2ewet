package configs

import "core-traceability-server/configs/internal"

type JaegerConf struct {
	FrontendServiceName string
	BackendServiceName  string
	DatabaseServiceName string
	GetURL              string
	PostURL             string
}

func GetJaegerConfig() JaegerConf {
	return JaegerConf{
		FrontendServiceName: internal.GetEnv("TELEMETRY_FRONTEND_SERVICE_NAME", "green-it-frontend"),
		BackendServiceName:  internal.GetEnv("TELEMETRY_BACKEND_SERVICE_NAME", "green-it-backend"),
		DatabaseServiceName: internal.GetEnv("TELEMETRY_DATABASE_SERVICE_NAME", "green-it-database"),
		GetURL:              internal.GetEnv("TELEMETRY_BACKEND_GET_URL", "localhost:16685"),
		PostURL:             internal.GetEnv("TELEMETRY_BACKEND_POST_URL", "http://localhost:4320/v1/traces"),
	}
}
