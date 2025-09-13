package configs

import "core-traceability-server/configs/internal"

type ElasticConfig struct {
	ApiKey  string
	Index   string
	GetURL  string
	PostURL string
}

func GetElasticConfig() ElasticConfig {
	return ElasticConfig{
		ApiKey:  internal.GetEnv("ELASTIC_API_KEY", ""),
		Index:   internal.GetEnv("ELASTIC_INDEX", "green-it"),
		GetURL:  internal.GetEnv("TELEMETRY_BACKEND_GET_URL", "http://localhost:9200/green-it/_search"),
		PostURL: internal.GetEnv("TELEMETRY_BACKEND_POST_URL", "http://localhost:9200/_bulk"),
	}
}
