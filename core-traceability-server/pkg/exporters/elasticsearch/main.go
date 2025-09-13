package elasticsearch

import (
	"bytes"
	"core-traceability-server/configs"
	"core-traceability-server/pkg/common"
	internal "core-traceability-server/pkg/internal/elasticsearch"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type ElasticsearchExporer struct {
	config *configs.ElasticConfig
	client *http.Client
}

func NewElasticsearchExporter(config *configs.ElasticConfig) *ElasticsearchExporer {
	return &ElasticsearchExporer{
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

func (e *ElasticsearchExporer) SaveEnrichedTrace(enrichedTrace common.Trace) error {

	esDocs := e.convertCoreTraceToElasticsearch(enrichedTrace)

	var bulkBody bytes.Buffer
	for _, doc := range esDocs {

		indexMeta := map[string]any{
			"index": map[string]any{
				"_index": e.config.Index,
			},
		}

		metaBytes, err := json.Marshal(indexMeta)
		if err != nil {
			return fmt.Errorf("failed to marshal index metadata: %w", err)
		}
		bulkBody.Write(metaBytes)
		bulkBody.WriteString("\n")

		docBytes, err := json.Marshal(doc)
		if err != nil {
			return fmt.Errorf("failed to marshal document: %w", err)
		}
		bulkBody.Write(docBytes)
		bulkBody.WriteString("\n")
	}

	url := fmt.Sprintf("%s/_bulk", e.config.PostURL)

	req, err := http.NewRequest("POST", url, &bulkBody)
	if err != nil {
		return fmt.Errorf("failed to create bulk request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-ndjson")
	if e.config.ApiKey != "" {
		req.Header.Set("Authorization", "ApiKey "+e.config.ApiKey)
	}

	resp, err := e.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute bulk request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("elasticsearch bulk request failed with status: %d", resp.StatusCode)
	}

	fmt.Printf("Successfully saved trace to Elasticsearch\n")
	return nil
}

func (e *ElasticsearchExporer) convertCoreTraceToElasticsearch(trace common.Trace) []internal.ElasticsearchSpan {

	esDocs := make([]internal.ElasticsearchSpan, 0, len(trace.ScopeSpans))
	for _, span := range trace.ScopeSpans[0].Spans {

		attributes := make(map[string]any)
		for _, attr := range span.Attributes {
			if attr.Value.StringValue != nil {
				attributes[attr.Key] = *attr.Value.StringValue
			} else if attr.Value.IntValue != nil {
				attributes[attr.Key] = *attr.Value.IntValue
			} else if attr.Value.DoubleValue != nil {
				attributes[attr.Key] = *attr.Value.DoubleValue
			} else if attr.Value.BoolValue != nil {
				attributes[attr.Key] = *attr.Value.BoolValue
			} else if attr.Value.ArrayValue != nil {
				arrayValues := make([]any, 0, len(attr.Value.ArrayValue.Values))
				for _, arrayVal := range attr.Value.ArrayValue.Values {
					if arrayVal.StringValue != nil {
						arrayValues = append(arrayValues, *arrayVal.StringValue)
					} else if arrayVal.IntValue != nil {
						arrayValues = append(arrayValues, *arrayVal.IntValue)
					} else if arrayVal.DoubleValue != nil {
						arrayValues = append(arrayValues, *arrayVal.DoubleValue)
					} else if arrayVal.BoolValue != nil {
						arrayValues = append(arrayValues, *arrayVal.BoolValue)
					}
				}
				attributes[attr.Key] = arrayValues
			}
		}

		resource := internal.ElasticsearchResource{
			Service: internal.ElasticsearchService{
				Name:    "",
				Version: "",
			},
			Telemetry: internal.ElasticsearchTelemetry{
				SDK: internal.ElasticsearchSDK{
					Language: "",
					Name:     "",
					Version:  "",
				},
			},
		}

		for _, attr := range trace.Resource.Attributes {
			switch attr.Key {
			case "service.name":
				if attr.Value.StringValue != nil {
					resource.Service.Name = *attr.Value.StringValue
				}
			case "service.version":
				if attr.Value.StringValue != nil {
					resource.Service.Version = *attr.Value.StringValue
				}
			case "telemetry.sdk.language":
				if attr.Value.StringValue != nil {
					resource.Telemetry.SDK.Language = *attr.Value.StringValue
				}
			case "telemetry.sdk.name":
				if attr.Value.StringValue != nil {
					resource.Telemetry.SDK.Name = *attr.Value.StringValue
				}
			case "telemetry.sdk.version":
				if attr.Value.StringValue != nil {
					resource.Telemetry.SDK.Version = *attr.Value.StringValue
				}
			}
		}

		esDoc := internal.ElasticsearchSpan{
			Timestamp:    time.Unix(0, span.StartTimeUnixNano),
			TraceID:      span.TraceID,
			SpanID:       span.SpanID,
			ParentSpanID: span.ParentSpanID,
			Name:         span.Name,
			EndTimestamp: time.Unix(0, span.EndTimeUnixNano),
			Duration:     span.EndTimeUnixNano - span.StartTimeUnixNano,
			Attributes:   attributes,
			Resource:     resource,
			Scope: internal.ElasticsearchScope{
				Name:    trace.ScopeSpans[0].Scope.Name,
				Version: trace.ScopeSpans[0].Scope.Version,
			},
		}

		esDocs = append(esDocs, esDoc)
	}
	return esDocs
}
