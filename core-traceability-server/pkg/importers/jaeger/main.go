package jaeger

import (
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"sort"
	"time"

	"core-traceability-server/configs"
	"core-traceability-server/pkg/common"
	pb "core-traceability-server/pkg/importers/jaeger/proto/output"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type JaegerImporter struct {
	config *configs.JaegerConf
}

func NewJaegerImporter(config *configs.JaegerConf) *JaegerImporter {
	return &JaegerImporter{
		config: config,
	}
}

func (e *JaegerImporter) GetFrontendEnergyTrace(id string) (common.Trace, error) {
	conn, err := grpc.NewClient(e.config.GetURL, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return common.Trace{}, fmt.Errorf("failed to connect to Jaeger: %w", err)
	}
	defer conn.Close()

	client := pb.NewQueryServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	request := &pb.GetTraceRequest{
		TraceId: id,
	}

	stream, err := client.GetTrace(ctx, request)
	if err != nil {
		return common.Trace{}, fmt.Errorf("GetTrace failed: %w", err)
	}

	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("Error receiving stream data: %v", err)
			break
		}

		if resp != nil && resp.ResourceSpans != nil {
			for _, pbTrace := range resp.ResourceSpans {
				trace := convertProtobufResourceSpansToCore(pbTrace)
				return trace, nil
			}
		}
	}

	return common.Trace{}, fmt.Errorf("trace not found")
}

func (e *JaegerImporter) GetUserInteractionsTraces(startTime, endTime int64, userId common.UserID, events []string) ([]common.Trace, error) {
	conn, err := grpc.NewClient(e.config.GetURL, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Jaeger: %w", err)
	}
	defer conn.Close()

	client := pb.NewQueryServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var allTraces []common.Trace

	start := &time.Time{}
	*start = time.Unix(0, startTime)
	end := &time.Time{}
	*end = time.Unix(0, endTime)

	for _, eventType := range events {
		query := &pb.TraceQueryParameters{
			ServiceName: e.config.FrontendServiceName,
			Attributes: map[string]string{
				"app.user.id":     string(userId),
				"event_type":      eventType,
				"otel.scope.name": "@opentelemetry/instrumentation-user-interaction",
			},
			StartTimeMin: timestamppb.New(*start),
			StartTimeMax: timestamppb.New(*end),
		}

		stream, err := client.FindTraces(ctx, &pb.FindTracesRequest{Query: query})
		if err != nil {
			log.Printf("FindTraces failed for event type %s: %v", eventType, err)
			continue
		}

		for {
			resp, err := stream.Recv()
			if err == io.EOF {
				break
			}
			if err != nil {
				log.Printf("Error receiving stream data: %v", err)
				break
			}

			if resp != nil && resp.ResourceSpans != nil {
				for _, pbTrace := range resp.ResourceSpans {
					trace := convertProtobufResourceSpansToCore(pbTrace)
					allTraces = append(allTraces, trace)
				}
			}
		}
	}

	sort.Slice(allTraces, func(i, j int) bool {
		return allTraces[i].ScopeSpans[0].Spans[0].StartTimeUnixNano < allTraces[j].ScopeSpans[0].Spans[0].StartTimeUnixNano
	})

	return allTraces, nil
}

func (e *JaegerImporter) GetFrontendHttpTraces(startTime, endTime int64, userId common.UserID) ([]common.Trace, error) {
	conn, err := grpc.NewClient(e.config.GetURL, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Jaeger: %w", err)
	}
	defer conn.Close()

	client := pb.NewQueryServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	query := &pb.TraceQueryParameters{
		ServiceName: e.config.FrontendServiceName,
		Attributes: map[string]string{
			"app.user.id":     string(userId),
			"otel.scope.name": "@opentelemetry/instrumentation-fetch",
		},
		StartTimeMin: timestamppb.New(time.Unix(0, startTime)),
		StartTimeMax: timestamppb.New(time.Unix(0, endTime)),
	}

	stream, err := client.FindTraces(ctx, &pb.FindTracesRequest{Query: query})
	if err != nil {
		return nil, fmt.Errorf("FindTraces failed: %w", err)
	}

	var allTraces []common.Trace

	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("Error receiving stream data: %v", err)
			break
		}

		if resp != nil && resp.ResourceSpans != nil {
			for _, pbTrace := range resp.ResourceSpans {
				trace := convertProtobufResourceSpansToCore(pbTrace)
				allTraces = append(allTraces, trace)
			}
		}
	}

	query2 := &pb.TraceQueryParameters{
		ServiceName: e.config.FrontendServiceName,
		Attributes: map[string]string{
			"app.user.id":     string(userId),
			"otel.scope.name": "@opentelemetry/instrumentation-xml-http-request",
		},
		StartTimeMin: timestamppb.New(time.Unix(0, startTime)),
		StartTimeMax: timestamppb.New(time.Unix(0, endTime)),
	}

	stream2, err2 := client.FindTraces(ctx, &pb.FindTracesRequest{Query: query2})
	if err2 != nil {
		return nil, fmt.Errorf("FindTraces failed: %w", err2)
	}

	for {
		resp2, err2 := stream2.Recv()
		if err2 == io.EOF {
			break
		}
		if err2 != nil {
			log.Printf("Error receiving stream data: %v", err2)
			break
		}

		if resp2 != nil && resp2.ResourceSpans != nil {
			for _, pbTrace := range resp2.ResourceSpans {
				trace := convertProtobufResourceSpansToCore(pbTrace)
				allTraces = append(allTraces, trace)
			}
		}
	}

	sort.Slice(allTraces, func(i, j int) bool {
		return allTraces[i].ScopeSpans[0].Spans[0].StartTimeUnixNano < allTraces[j].ScopeSpans[0].Spans[0].StartTimeUnixNano
	})

	return allTraces, nil
}

func (e *JaegerImporter) GetBackendHttpTraces(startTime, endTime int64, userId common.UserID) ([]common.Trace, []common.Trace, error) {
	conn, err := grpc.NewClient(e.config.GetURL, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to connect to Jaeger: %w", err)
	}
	defer conn.Close()

	client := pb.NewQueryServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	query := &pb.TraceQueryParameters{
		StartTimeMin: timestamppb.New(time.Unix(0, startTime)),
		StartTimeMax: timestamppb.New(time.Unix(0, endTime)),
		ServiceName:  e.config.BackendServiceName,
		Attributes: map[string]string{
			"enduser.id":      string(userId),
			"otel.scope.name": "io.opentelemetry.tomcat-10.0",
		},
	}

	stream, err := client.FindTraces(ctx, &pb.FindTracesRequest{Query: query})
	if err != nil {
		return nil, nil, fmt.Errorf("FindTraces failed: %w", err)
	}

	var httpTraces []common.Trace
	var databaseTraces []common.Trace
	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("Error receiving stream data: %v", err)
			break
		}
		if resp == nil || resp.ResourceSpans == nil {
			continue
		}

		for _, pbTrace := range resp.ResourceSpans {
			protobufTrace := convertProtobufResourceSpansToCore(pbTrace)
			httpTrace := common.Trace{
				Resource:   protobufTrace.Resource,
				ScopeSpans: make([]common.ScopeSpan, 0),
			}
			databaseTrace := common.Trace{
				Resource: protobufTrace.Resource,
				ScopeSpans: []common.ScopeSpan{
					{
						Scope: common.Scope{
							Name:    "io.opentelemetry.jdbc",
							Version: "1.0",
						},
						Spans: make([]common.Span, 0),
					},
				},
			}
			for _, scopeSpan := range protobufTrace.ScopeSpans {
				switch scopeSpan.Scope.Name {
				case "io.opentelemetry.tomcat-10.0":
					httpTrace.ScopeSpans = append(httpTrace.ScopeSpans, scopeSpan)
				case "io.opentelemetry.jdbc":
					for _, span := range scopeSpan.Spans {
						for _, attr := range span.Attributes {
							if attr.Key == "db.operation" {
								databaseTrace.ScopeSpans[0].Spans = append(databaseTrace.ScopeSpans[0].Spans, span)
								break
							}
						}
					}
				}
			}
			httpTraces = append(httpTraces, httpTrace)
			sort.Slice(databaseTrace.ScopeSpans[0].Spans, func(i, j int) bool {
				return databaseTrace.ScopeSpans[0].Spans[i].StartTimeUnixNano < databaseTrace.ScopeSpans[0].Spans[j].StartTimeUnixNano
			})
			databaseTraces = append(databaseTraces, databaseTrace)
		}
	}

	sort.Slice(httpTraces, func(i, j int) bool {
		return httpTraces[i].ScopeSpans[0].Spans[0].StartTimeUnixNano < httpTraces[j].ScopeSpans[0].Spans[0].StartTimeUnixNano
	})

	return httpTraces, databaseTraces, nil
}

func (e *JaegerImporter) GetDatabasePowerTraces(startTime, endTime int64) ([]common.Trace, error) {
	conn, err := grpc.NewClient(e.config.GetURL, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Jaeger: %w", err)
	}
	defer conn.Close()

	client := pb.NewQueryServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	query := &pb.TraceQueryParameters{
		ServiceName: e.config.DatabaseServiceName,
		Attributes: map[string]string{
			"otel.scope.name": "database-agent",
		},
		StartTimeMin: timestamppb.New(time.Unix(0, startTime)),
		StartTimeMax: timestamppb.New(time.Unix(0, endTime)),
	}

	stream, err := client.FindTraces(ctx, &pb.FindTracesRequest{Query: query})
	if err != nil {
		return nil, fmt.Errorf("FindTraces failed: %w", err)
	}

	var allTraces []common.Trace

	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("Error receiving stream data: %v", err)
			break
		}

		if resp != nil && resp.ResourceSpans != nil {
			for _, pbTrace := range resp.ResourceSpans {
				trace := convertProtobufResourceSpansToCore(pbTrace)
				allTraces = append(allTraces, trace)
			}
		}
	}

	sort.Slice(allTraces, func(i, j int) bool {
		return allTraces[i].ScopeSpans[0].Spans[0].StartTimeUnixNano < allTraces[j].ScopeSpans[0].Spans[0].StartTimeUnixNano
	})

	return allTraces, nil
}

func convertBytes(b []byte) string {
	return hex.EncodeToString(b)
}

func convertProtobufResourceSpansToCore(pbResourceSpans *pb.ResourceSpans) common.Trace {
	if pbResourceSpans == nil {
		return common.Trace{}
	}

	trace := common.Trace{
		Resource:   convertProtobufResourceToCore(pbResourceSpans.Resource),
		ScopeSpans: make([]common.ScopeSpan, 0, len(pbResourceSpans.ScopeSpans)),
	}

	for _, pbScopeSpan := range pbResourceSpans.ScopeSpans {
		if pbScopeSpan != nil {
			trace.ScopeSpans = append(trace.ScopeSpans, convertProtobufScopeSpanToCore(pbScopeSpan))
		}
	}

	return trace
}

func convertProtobufResourceToCore(pbResource *pb.Resource) common.Resource {
	if pbResource == nil {
		return common.Resource{}
	}

	resource := common.Resource{
		Attributes: make([]common.Attribute, 0, len(pbResource.Attributes)),
	}

	for _, pbAttr := range pbResource.Attributes {
		if pbAttr != nil {
			resource.Attributes = append(resource.Attributes, convertProtobufKeyValueToCore(pbAttr))
		}
	}

	return resource
}

func convertProtobufScopeSpanToCore(pbScopeSpan *pb.ScopeSpans) common.ScopeSpan {
	if pbScopeSpan == nil {
		return common.ScopeSpan{}
	}

	scopeSpan := common.ScopeSpan{
		Scope: convertProtobufInstrumentationScopeToCore(pbScopeSpan.Scope),
		Spans: make([]common.Span, 0, len(pbScopeSpan.Spans)),
	}

	for _, pbSpan := range pbScopeSpan.Spans {
		if pbSpan != nil {
			scopeSpan.Spans = append(scopeSpan.Spans, convertProtobufSpanToCore(pbSpan))
		}
	}

	return scopeSpan
}

func convertProtobufInstrumentationScopeToCore(pbScope *pb.InstrumentationScope) common.Scope {
	if pbScope == nil {
		return common.Scope{}
	}

	return common.Scope{
		Name:    pbScope.Name,
		Version: pbScope.Version,
	}
}

func convertProtobufSpanToCore(pbSpan *pb.Span) common.Span {
	if pbSpan == nil {
		return common.Span{}
	}

	span := common.Span{
		TraceID:           convertBytes(pbSpan.TraceId),
		SpanID:            convertBytes(pbSpan.SpanId),
		ParentSpanID:      convertBytes(pbSpan.ParentSpanId),
		Name:              pbSpan.Name,
		StartTimeUnixNano: int64(pbSpan.StartTimeUnixNano),
		EndTimeUnixNano:   int64(pbSpan.EndTimeUnixNano),
		Attributes:        make([]common.Attribute, 0, len(pbSpan.Attributes)),
	}

	for _, pbAttr := range pbSpan.Attributes {
		if pbAttr != nil {
			span.Attributes = append(span.Attributes, convertProtobufKeyValueToCore(pbAttr))
		}
	}

	return span
}

func convertProtobufKeyValueToCore(pbKeyValue *pb.KeyValue) common.Attribute {
	if pbKeyValue == nil {
		return common.Attribute{}
	}

	return common.Attribute{
		Key:   pbKeyValue.Key,
		Value: convertProtobufAnyValueToCore(pbKeyValue.Value),
	}
}

func convertProtobufAnyValueToCore(pbValue *pb.AnyValue) common.Value {
	if pbValue == nil {
		return common.Value{}
	}

	switch v := pbValue.Value.(type) {
	case *pb.AnyValue_StringValue:
		return common.Value{StringValue: &v.StringValue}
	case *pb.AnyValue_IntValue:
		return common.Value{IntValue: &v.IntValue}
	case *pb.AnyValue_DoubleValue:
		return common.Value{DoubleValue: &v.DoubleValue}
	case *pb.AnyValue_BoolValue:
		return common.Value{BoolValue: &v.BoolValue}
	case *pb.AnyValue_ArrayValue:
		arrayValue := convertProtobufArrayValueToCore(v.ArrayValue)
		return common.Value{ArrayValue: &arrayValue}
	case *pb.AnyValue_BytesValue:
		bytesStr := convertBytes(v.BytesValue)
		return common.Value{StringValue: &bytesStr}
	default:
		return common.Value{}
	}
}

func convertProtobufArrayValueToCore(pbArrayValue *pb.ArrayValue) common.ArrayValue {
	if pbArrayValue == nil {
		return common.ArrayValue{}
	}

	arrayValue := common.ArrayValue{
		Values: make([]common.Value, 0, len(pbArrayValue.Values)),
	}

	for _, pbValue := range pbArrayValue.Values {
		if pbValue != nil {
			arrayValue.Values = append(arrayValue.Values, convertProtobufAnyValueToCore(pbValue))
		}
	}

	return arrayValue
}
