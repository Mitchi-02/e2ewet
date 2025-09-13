package common

import "net/http"

type Trace struct {
	Resource   Resource    `json:"resource"`
	ScopeSpans []ScopeSpan `json:"scopeSpans"`
}

type Resource struct {
	Attributes []Attribute `json:"attributes"`
}

type ScopeSpan struct {
	Scope Scope  `json:"scope"`
	Spans []Span `json:"spans"`
}

type Scope struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type Span struct {
	TraceID           string      `json:"traceId"`
	SpanID            string      `json:"spanId"`
	ParentSpanID      string      `json:"parentSpanId,omitempty"`
	Name              string      `json:"name"`
	StartTimeUnixNano int64       `json:"startTimeUnixNano"`
	EndTimeUnixNano   int64       `json:"endTimeUnixNano"`
	Attributes        []Attribute `json:"attributes"`
}

type Attribute struct {
	Key   string `json:"key"`
	Value Value  `json:"value"`
}

type Value struct {
	StringValue *string     `json:"stringValue,omitempty"`
	IntValue    *int64      `json:"intValue,omitempty"`
	DoubleValue *float64    `json:"doubleValue,omitempty"`
	BoolValue   *bool       `json:"boolValue,omitempty"`
	ArrayValue  *ArrayValue `json:"arrayValue,omitempty"`
}

type ArrayValue struct {
	Values []Value `json:"values"`
}

type OtelBody struct {
	ResourceSpans []Trace `json:"resourceSpans"`
}

type UserID string

// create importer interface
type Importer interface {
	GetFrontendEnergyTrace(id string) (Trace, error)
	GetUserInteractionsTraces(startTime, endTime int64, userId UserID, events []string) ([]Trace, error)
	GetFrontendHttpTraces(startTime, endTime int64, userId UserID) ([]Trace, error)
	GetBackendHttpTraces(startTime, endTime int64, userId UserID) ([]Trace, []Trace, error)
	GetDatabasePowerTraces(startTime, endTime int64) ([]Trace, error)
}

type Exporter interface {
	SaveEnrichedTrace(enrichedTrace Trace) error
}

type FrontendMapper interface {
	ComposeTraces(energyTrace Trace, userInteractionsTraces, httpTraces []Trace, defaultEndTime int64) []UserEvent
	CalculateFrontendEnergyConsumption(trace Trace) float64
}

type BackendEnergyCalculator interface {
	CalculateEnergyConsumption(trace Trace) (float64, string, string, string, int64)
}

type DatabaseEnergyCalculator interface {
	CalculateEnergyConsumption(span Span) (float64, string, string, string, int64, int64)
}

type Orchestrator interface {
	Run(w http.ResponseWriter, r *http.Request)
}

type EnergyBreakdown struct {
	Total    float64 `json:"total"`
	Frontend float64 `json:"frontend"`
	Backend  float64 `json:"backend"`
	Database float64 `json:"database"`
}

type Duration struct {
	StartTime int64 `json:"startTime"` // ISO8601 timestamp
	EndTime   int64 `json:"endTime"`   // ISO8601 timestamp
}

type CoarseGrainedResponse struct {
	Type     string          `json:"type"`
	TraceID  string          `json:"traceId"`
	Energy   EnergyBreakdown `json:"energy"`
	Duration Duration        `json:"duration"`
}

type DatabaseQuery struct {
	SpanID           string  `json:"spanId"`
	Statement        string  `json:"statement"`
	Database         string  `json:"-"`
	ConnectionString string  `json:"-"`
	StartTime        int64   `json:"-"`
	EndTime          int64   `json:"-"`
	Energy           float64 `json:"energy"`
}

type BackendInfo struct {
	SpanID          string          `json:"spanId"`
	Route           string          `json:"route"`
	Energy          EnergyBreakdown `json:"energy"`
	DatabaseQueries []DatabaseQuery `json:"databaseQueries"`
}

type HTTPRequest struct {
	SpanID    string      `json:"spanId"`
	Method    string      `json:"method"`
	URL       string      `json:"url"`
	StartTime int64       `json:"startTime"` // ISO8601 timestamp
	EndTime   int64       `json:"endTime"`   // ISO8601 timestamp
	Backend   BackendInfo `json:"backend"`
}

type UserEvent struct {
	SpanID       string          `json:"spanId"`
	EventType    string          `json:"eventType"`
	Target       string          `json:"target"`
	Timestamp    int64           `json:"timestamp"` // ISO8601 timestamp
	Energy       EnergyBreakdown `json:"energy"`
	HTTPRequests []HTTPRequest   `json:"httpRequests"`
}

type FineGrainedResponse struct {
	Type       string          `json:"type"`
	TraceID    string          `json:"traceId"`
	Energy     EnergyBreakdown `json:"energy"`
	Duration   Duration        `json:"duration"`
	UserEvents []UserEvent     `json:"userEvents"`
}
