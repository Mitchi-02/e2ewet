package elasticsearch

import (
	"time"
)

type ElasticsearchSpan struct {
	Timestamp    time.Time             `json:"@timestamp"`
	TraceID      string                `json:"TraceId"`
	SpanID       string                `json:"SpanId"`
	ParentSpanID string                `json:"ParentSpanId,omitempty"`
	Name         string                `json:"Name"`
	EndTimestamp time.Time             `json:"EndTimestamp"`
	Duration     int64                 `json:"Duration"`
	Attributes   map[string]any        `json:"Attributes"`
	Resource     ElasticsearchResource `json:"Resource"`
	Scope        ElasticsearchScope    `json:"Scope"`
}

type ElasticsearchResource struct {
	Service   ElasticsearchService   `json:"service"`
	Telemetry ElasticsearchTelemetry `json:"telemetry"`
}

type ElasticsearchService struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type ElasticsearchTelemetry struct {
	SDK ElasticsearchSDK `json:"sdk"`
}

type ElasticsearchSDK struct {
	Language string `json:"language"`
	Name     string `json:"name"`
	Version  string `json:"version"`
}

type ElasticsearchScope struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type ElasticsearchQuery struct {
	Query ElasticsearchQueryBody `json:"query"`
	Sort  []map[string]any       `json:"sort,omitempty"`
	Size  int                    `json:"size,omitempty"`
	Aggs  map[string]any         `json:"aggs,omitempty"`
}

type ElasticsearchQueryBody struct {
	Bool ElasticsearchBoolQuery `json:"bool"`
}

type ElasticsearchBoolQuery struct {
	Must   []map[string]any `json:"must,omitempty"`
	Filter []map[string]any `json:"filter,omitempty"`
}

type ElasticsearchResponse struct {
	Hits         ElasticsearchHits `json:"hits"`
	Aggregations map[string]any    `json:"aggregations,omitempty"`
}

type ElasticsearchHits struct {
	Hits []ElasticsearchDocument `json:"hits"`
}

type ElasticsearchDocument struct {
	Source ElasticsearchSpan `json:"_source"`
}
