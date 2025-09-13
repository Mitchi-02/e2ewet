package elasticsearch

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"

	"core-traceability-server/configs"
	"core-traceability-server/pkg/common"
	"core-traceability-server/pkg/internal/elasticsearch"
)

type ElasticsearchImporter struct {
	config *configs.ElasticConfig
	client *http.Client
}

func NewElasticsearchImporter(config *configs.ElasticConfig) *ElasticsearchImporter {
	return &ElasticsearchImporter{
		config: config,
		client: &http.Client{
			Timeout: 3600 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: true,
				},
			},
		},
	}
}

func (e *ElasticsearchImporter) GetFrontendEnergyTrace(id string) (common.Trace, error) {
	query := elasticsearch.ElasticsearchQuery{
		Query: elasticsearch.ElasticsearchQueryBody{
			Bool: elasticsearch.ElasticsearchBoolQuery{
				Must: []map[string]any{
					{
						"match": map[string]any{
							"TraceId": id,
						},
					},
				},
			},
		},
		Sort: []map[string]any{
			{
				"@timestamp": map[string]any{
					"order": "asc",
				},
			},
		},
		Size: 10000,
	}

	spans, err := e.executeSearchQuery(query)

	if err != nil {
		return common.Trace{}, fmt.Errorf("failed to search energy traces: %w", err)
	}

	if len(spans) == 0 {
		return common.Trace{}, fmt.Errorf("no energy trace found for id %s", id)
	}

	// Build a single trace with all energy spans
	allSpans := make([]common.Span, 0, len(spans))
	resource := e.buildResourceFromElasticsearchSpan(spans[0].Source)
	scope := e.buildScopeFromElasticsearchSpan(spans[0].Source)

	for _, doc := range spans {
		span := e.convertElasticsearchSpanToCore(doc.Source)
		allSpans = append(allSpans, span)
	}

	trace := common.Trace{
		Resource: resource,
		ScopeSpans: []common.ScopeSpan{
			{
				Scope: scope,
				Spans: allSpans,
			},
		},
	}

	return trace, nil
}

func (e *ElasticsearchImporter) GetUserInteractionsTraces(startTime, endTime int64, userId common.UserID, events []string) ([]common.Trace, error) {
	query := elasticsearch.ElasticsearchQuery{
		Query: elasticsearch.ElasticsearchQueryBody{
			Bool: elasticsearch.ElasticsearchBoolQuery{
				Must: []map[string]any{
					{
						"term": map[string]any{
							"Scope.name.keyword": "@opentelemetry/instrumentation-user-interaction",
						},
					},
					{
						"match": map[string]any{
							"Attributes.app.user.id": string(userId),
						},
					},
					{
						"terms": map[string]any{
							"Attributes.event_type": events,
						},
					},
					{
						"range": map[string]any{
							"@timestamp": map[string]any{
								"gte": time.Unix(0, startTime).Format(time.RFC3339),
								"lt":  time.Unix(0, endTime).Format(time.RFC3339),
							},
						},
					},
				},
			},
		},
		Sort: []map[string]any{
			{
				"@timestamp": map[string]any{
					"order": "asc",
				},
			},
		},
		Size: 1000,
	}

	spans, err := e.executeSearchQuery(query)
	if err != nil {
		return nil, fmt.Errorf("failed to search user interaction traces: %w", err)
	}

	// For user interactions, create one trace per span
	traces := make([]common.Trace, 0, len(spans))
	for _, doc := range spans {
		span := e.convertElasticsearchSpanToCore(doc.Source)
		resource := e.buildResourceFromElasticsearchSpan(doc.Source)
		scope := e.buildScopeFromElasticsearchSpan(doc.Source)

		trace := common.Trace{
			Resource: resource,
			ScopeSpans: []common.ScopeSpan{
				{
					Scope: scope,
					Spans: []common.Span{span},
				},
			},
		}
		traces = append(traces, trace)
	}

	return traces, nil
}

func (e *ElasticsearchImporter) GetFrontendHttpTraces(startTime, endTime int64, userId common.UserID) ([]common.Trace, error) {
	query := elasticsearch.ElasticsearchQuery{
		Query: elasticsearch.ElasticsearchQueryBody{
			Bool: elasticsearch.ElasticsearchBoolQuery{
				Must: []map[string]any{
					{
						"terms": map[string]any{
							"Scope.name.keyword": []string{
								"@opentelemetry/instrumentation-xml-http-request",
								"@opentelemetry/instrumentation-fetch",
							},
						},
					},
					{
						"match": map[string]any{
							"Attributes.app.user.id": string(userId),
						},
					},
					{
						"range": map[string]any{
							"@timestamp": map[string]any{
								"gte": time.Unix(0, startTime).Format(time.RFC3339),
								"lt":  time.Unix(0, endTime).Format(time.RFC3339),
							},
						},
					},
				},
			},
		},
		Sort: []map[string]any{
			{
				"@timestamp": map[string]any{
					"order": "asc",
				},
			},
		},
		Size: 1000,
	}

	spans, err := e.executeSearchQuery(query)
	if err != nil {
		return nil, fmt.Errorf("failed to search HTTP traces: %w", err)
	}

	traces := make([]common.Trace, 0, len(spans))
	for _, doc := range spans {
		span := e.convertElasticsearchSpanToCore(doc.Source)
		resource := e.buildResourceFromElasticsearchSpan(doc.Source)
		scope := e.buildScopeFromElasticsearchSpan(doc.Source)

		trace := common.Trace{
			Resource: resource,
			ScopeSpans: []common.ScopeSpan{
				{
					Scope: scope,
					Spans: []common.Span{span},
				},
			},
		}
		traces = append(traces, trace)
	}

	return traces, nil
}

func (e *ElasticsearchImporter) GetBackendHttpTraces(startTime, endTime int64, userId common.UserID) ([]common.Trace, []common.Trace, error) {
	httpQuery := elasticsearch.ElasticsearchQuery{
		Query: elasticsearch.ElasticsearchQueryBody{
			Bool: elasticsearch.ElasticsearchBoolQuery{
				Must: []map[string]any{
					{
						"term": map[string]any{
							"Scope.name.keyword": "io.opentelemetry.tomcat-10.0",
						},
					},
					{
						"match": map[string]any{
							"Attributes.enduser.id": string(userId),
						},
					},
					{
						"range": map[string]any{
							"@timestamp": map[string]any{
								"gte": time.Unix(0, startTime).Format(time.RFC3339),
								"lt":  time.Unix(0, endTime).Format(time.RFC3339),
							},
						},
					},
				},
			},
		},
		Sort: []map[string]any{
			{
				"@timestamp": map[string]any{
					"order": "asc",
				},
			},
		},
		Size: 1000,
	}

	httpSpans, err := e.executeSearchQuery(httpQuery)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to search backend HTTP traces: %w", err)
	}

	// Build HTTP traces
	httpTraces := make([]common.Trace, 0, len(httpSpans))
	databaseTraces := make([]common.Trace, 0)

	for _, doc := range httpSpans {
		span := e.convertElasticsearchSpanToCore(doc.Source)
		resource := e.buildResourceFromElasticsearchSpan(doc.Source)
		scope := e.buildScopeFromElasticsearchSpan(doc.Source)

		trace := common.Trace{
			Resource: resource,
			ScopeSpans: []common.ScopeSpan{
				{
					Scope: scope,
					Spans: []common.Span{span},
				},
			},
		}
		httpTraces = append(httpTraces, trace)

		databaseTrace := common.Trace{
			Resource:   resource,
			ScopeSpans: make([]common.ScopeSpan, 0),
		}

		databaseSpans, err := e.findDatabaseSpansForHttpSpans([]string{span.SpanID})
		sort.Slice(databaseSpans, func(i, j int) bool {
			return databaseSpans[i].StartTimeUnixNano < databaseSpans[j].StartTimeUnixNano
		})
		if err == nil {
			databaseTrace.ScopeSpans = append(databaseTrace.ScopeSpans, common.ScopeSpan{
				//scope doesnt matter
				Scope: scope,
				Spans: databaseSpans,
			})
		}
		databaseTraces = append(databaseTraces, databaseTrace)
	}

	return httpTraces, databaseTraces, nil
}

func (e *ElasticsearchImporter) findDatabaseSpansForHttpSpans(parentSpanIds []string) ([]common.Span, error) {
	if len(parentSpanIds) == 0 {
		return []common.Span{}, nil
	}

	childQuery := elasticsearch.ElasticsearchQuery{
		Query: elasticsearch.ElasticsearchQueryBody{
			Bool: elasticsearch.ElasticsearchBoolQuery{
				Must: []map[string]any{
					{
						"terms": map[string]any{
							"ParentSpanId": parentSpanIds,
						},
					},
				},
			},
		},
		Sort: []map[string]any{
			{
				"@timestamp": map[string]any{
					"order": "asc",
				},
			},
		},
		Size: 10000,
	}

	childSpans, err := e.executeSearchQuery(childQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to search child spans: %w", err)
	}

	var databaseSpans []common.Span
	var nextLevelSpanIds []string

	for _, doc := range childSpans {
		span := e.convertElasticsearchSpanToCore(doc.Source)

		for _, attr := range span.Attributes {
			if attr.Key == "db.operation" && attr.Value.StringValue != nil {
				databaseSpans = append(databaseSpans, span)
				break
			}
		}
		nextLevelSpanIds = append(nextLevelSpanIds, span.SpanID)
	}

	deeperDatabaseSpans, err := e.findDatabaseSpansForHttpSpans(nextLevelSpanIds)
	if err != nil {
		return nil, err
	}

	databaseSpans = append(databaseSpans, deeperDatabaseSpans...)

	return databaseSpans, nil
}

func (e *ElasticsearchImporter) GetDatabasePowerTraces(startTime, endTime int64) ([]common.Trace, error) {
	query := elasticsearch.ElasticsearchQuery{
		Query: elasticsearch.ElasticsearchQueryBody{
			Bool: elasticsearch.ElasticsearchBoolQuery{
				Must: []map[string]any{
					{
						"term": map[string]any{
							"Scope.name.keyword": "database-agent",
						},
					},
					{
						"range": map[string]any{
							"@timestamp": map[string]any{
								"gte": time.Unix(0, startTime).Format(time.RFC3339),
								"lt":  time.Unix(0, endTime).Format(time.RFC3339),
							},
						},
					},
				},
			},
		},
		Sort: []map[string]any{
			{
				"@timestamp": map[string]any{
					"order": "asc",
				},
			},
		},
		Size: 1000,
	}

	spans, err := e.executeSearchQuery(query)
	if err != nil {
		return nil, fmt.Errorf("failed to search db energy traces: %w", err)
	}

	traces := make([]common.Trace, 0, len(spans))
	for _, doc := range spans {
		span := e.convertElasticsearchSpanToCore(doc.Source)
		resource := e.buildResourceFromElasticsearchSpan(doc.Source)
		scope := e.buildScopeFromElasticsearchSpan(doc.Source)

		trace := common.Trace{
			Resource: resource,
			ScopeSpans: []common.ScopeSpan{
				{
					Scope: scope,
					Spans: []common.Span{span},
				},
			},
		}
		traces = append(traces, trace)
	}

	return traces, nil
}

func (e *ElasticsearchImporter) executeSearchQuery(query elasticsearch.ElasticsearchQuery) ([]elasticsearch.ElasticsearchDocument, error) {
	queryBytes, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal query: %w", err)
	}

	req, err := http.NewRequest("POST", e.config.GetURL, bytes.NewBuffer(queryBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if e.config.ApiKey != "" {
		req.Header.Set("Authorization", "ApiKey "+e.config.ApiKey)
	}

	resp, err := e.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute search: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("elasticsearch returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var esResponse elasticsearch.ElasticsearchResponse
	if err := json.Unmarshal(body, &esResponse); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return esResponse.Hits.Hits, nil
}

func (e *ElasticsearchImporter) flattenMap(prefix string, m map[string]any, result map[string]any) {
	for key, value := range m {
		newKey := key
		if prefix != "" {
			newKey = prefix + "." + key
		}

		switch v := value.(type) {
		case map[string]any:
			e.flattenMap(newKey, v, result)
		default:
			result[newKey] = value
		}
	}
}

func (e *ElasticsearchImporter) convertElasticsearchSpanToCore(esSpan elasticsearch.ElasticsearchSpan) common.Span {
	flattenedAttrs := make(map[string]any)
	e.flattenMap("", esSpan.Attributes, flattenedAttrs)

	attributes := make([]common.Attribute, 0, len(flattenedAttrs))
	for key, value := range flattenedAttrs {
		attr := common.Attribute{Key: key}
		switch v := value.(type) {
		case string:
			attr.Value = common.Value{StringValue: &v}
		case float64:
			attr.Value = common.Value{DoubleValue: &v}
		case int:
			int64Val := int64(v)
			attr.Value = common.Value{IntValue: &int64Val}
		case int64:
			attr.Value = common.Value{IntValue: &v}
		case bool:
			attr.Value = common.Value{BoolValue: &v}
		default:
			str := fmt.Sprintf("%v", v)
			attr.Value = common.Value{StringValue: &str}
		}
		attributes = append(attributes, attr)
	}

	return common.Span{
		TraceID:           esSpan.TraceID,
		SpanID:            esSpan.SpanID,
		ParentSpanID:      esSpan.ParentSpanID,
		Name:              esSpan.Name,
		StartTimeUnixNano: esSpan.Timestamp.UnixNano(),
		EndTimeUnixNano:   esSpan.EndTimestamp.UnixNano(),
		Attributes:        attributes,
	}
}

func (e *ElasticsearchImporter) buildResourceFromElasticsearchSpan(esSpan elasticsearch.ElasticsearchSpan) common.Resource {
	return common.Resource{
		Attributes: []common.Attribute{
			{
				Key:   "service.name",
				Value: common.Value{StringValue: &esSpan.Resource.Service.Name},
			},
			{
				Key:   "service.version",
				Value: common.Value{StringValue: &esSpan.Resource.Service.Version},
			},
			{
				Key:   "telemetry.sdk.language",
				Value: common.Value{StringValue: &esSpan.Resource.Telemetry.SDK.Language},
			},
			{
				Key:   "telemetry.sdk.name",
				Value: common.Value{StringValue: &esSpan.Resource.Telemetry.SDK.Name},
			},
			{
				Key:   "telemetry.sdk.version",
				Value: common.Value{StringValue: &esSpan.Resource.Telemetry.SDK.Version},
			},
		},
	}
}

func (e *ElasticsearchImporter) buildScopeFromElasticsearchSpan(esSpan elasticsearch.ElasticsearchSpan) common.Scope {
	return common.Scope{
		Name:    esSpan.Scope.Name,
		Version: esSpan.Scope.Version,
	}
}
