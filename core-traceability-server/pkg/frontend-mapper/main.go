package FrontendMapper

import (
	"core-traceability-server/pkg/common"
)

type FrontendMapper struct{}

func NewFrontendMapper() *FrontendMapper {
	return &FrontendMapper{}
}

func (f *FrontendMapper) CalculateFrontendEnergyConsumption(trace common.Trace) float64 {
	totalEnergy := 0.0

	for _, span := range trace.ScopeSpans[0].Spans {
		totalEnergy += f.getEnergyValue(span)
	}
	return totalEnergy / 1e15 // Convert from pWh to kWh
}

func (f *FrontendMapper) ComposeTraces(energyTrace common.Trace, userInteractionsTraces, httpTraces []common.Trace, defaultEndTime int64) []common.UserEvent {
	if len(userInteractionsTraces) == 0 {
		return []common.UserEvent{}
	}

	userEvents := make([]common.UserEvent, 0, len(userInteractionsTraces))

	for i, userTrace := range userInteractionsTraces {
		userSpan := userTrace.ScopeSpans[0].Spans[0]

		startTime := userSpan.StartTimeUnixNano
		endTime := defaultEndTime
		if i < len(userInteractionsTraces)-1 {
			endTime = userInteractionsTraces[i+1].ScopeSpans[0].Spans[0].StartTimeUnixNano
		}

		// Calculate energy consumption for this interval
		energyConsumption := f.calculateEnergyForInterval(energyTrace, startTime, endTime) / 1e15 // Convert from pWh to kWh

		// Find HTTP requests in this interval
		httpRequests := f.buildHTTPRequests(httpTraces, startTime, endTime)

		eventType, eventTarget := f.getUserEventTraceInfo(userSpan)
		userEvent := common.UserEvent{
			SpanID:    "",
			EventType: eventType,
			Target:    eventTarget,
			Timestamp: startTime,
			Energy: common.EnergyBreakdown{
				Total:    0,
				Frontend: energyConsumption,
				Backend:  0,
				Database: 0,
			},
			HTTPRequests: httpRequests,
		}

		userEvents = append(userEvents, userEvent)
	}

	return userEvents
}

func (f *FrontendMapper) calculateEnergyForInterval(energyTrace common.Trace, startTime, endTime int64) float64 {
	var totalEnergy float64

	if len(energyTrace.ScopeSpans) == 0 {
		return 0
	}

	for _, span := range energyTrace.ScopeSpans[0].Spans {
		if span.StartTimeUnixNano > startTime && span.StartTimeUnixNano <= endTime {
			totalEnergy += f.getEnergyValue(span)
		}
	}

	return totalEnergy // in pWh
}

func (f *FrontendMapper) buildHTTPRequests(httpTraces []common.Trace, startTime, endTime int64) []common.HTTPRequest {
	var httpRequests []common.HTTPRequest

	for _, trace := range httpTraces {
		span := trace.ScopeSpans[0].Spans[0]
		if span.StartTimeUnixNano >= startTime && span.StartTimeUnixNano < endTime {
			method, url := f.getHttpTraceInfo(span)
			httpRequest := common.HTTPRequest{
				SpanID:    "",
				Method:    method,
				URL:       url,
				StartTime: span.StartTimeUnixNano,
				EndTime:   span.EndTimeUnixNano,
				Backend: common.BackendInfo{
					SpanID: "",
					Route:  "",
					Energy: common.EnergyBreakdown{
						Total:    0,
						Backend:  0,
						Database: 0,
					},
					DatabaseQueries: []common.DatabaseQuery{},
				},
			}
			httpRequests = append(httpRequests, httpRequest)
		}
	}

	return httpRequests
}

func (f *FrontendMapper) getUserEventTraceInfo(span common.Span) (string, string) {
	eventType := ""
	eventTarget := ""
	for _, attr := range span.Attributes {
		if attr.Key == "event_type" && attr.Value.StringValue != nil {
			eventType = *attr.Value.StringValue
		} else if attr.Key == "target_xpath" && attr.Value.StringValue != nil {
			eventTarget = *attr.Value.StringValue
		}
	}
	return eventType, eventTarget
}

func (f *FrontendMapper) getHttpTraceInfo(span common.Span) (string, string) {
	method := ""
	url := ""
	for _, attr := range span.Attributes {
		if attr.Key == "http.method" && attr.Value.StringValue != nil {
			method = *attr.Value.StringValue
		} else if attr.Key == "http.url" && attr.Value.StringValue != nil {
			url = *attr.Value.StringValue
		}
	}
	return method, url
}

func (f *FrontendMapper) getEnergyValue(span common.Span) float64 {
	for _, attr := range span.Attributes {
		if attr.Key == "value" {
			if attr.Value.DoubleValue != nil {
				return *attr.Value.DoubleValue
			}
			if attr.Value.IntValue != nil {
				return float64(*attr.Value.IntValue)
			}
		}
	}
	return 0
}
