package jaeger

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"core-traceability-server/configs"
	"core-traceability-server/pkg/common"
)

type JaegerExporer struct {
	config *configs.JaegerConf
	client *http.Client
}

func NewJaegerExporter(config *configs.JaegerConf) *JaegerExporer {
	return &JaegerExporer{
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

func (e *JaegerExporer) SaveEnrichedTrace(enrichedTraces common.Trace) error {
	otelBody := common.OtelBody{
		ResourceSpans: []common.Trace{enrichedTraces},
	}

	jsonData, err := json.Marshal(otelBody)
	if err != nil {
		return fmt.Errorf("failed to marshal trace: %w", err)
	}

	req, err := http.NewRequest("POST", e.config.PostURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := e.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send trace: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("failed to send trace, status code: %d", resp.StatusCode)
	}

	return nil
}
