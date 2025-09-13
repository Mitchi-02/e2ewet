package databaseenergycalculator

import (
	"core-traceability-server/pkg/common"
	"fmt"
	"regexp"
	"strings"
	"time"
)

type DatabaseEnergyCalculator struct {
	importer common.Importer
}

func NewDatabaseEnergyCalculator(importer common.Importer) *DatabaseEnergyCalculator {
	return &DatabaseEnergyCalculator{
		importer: importer,
	}
}

func (d *DatabaseEnergyCalculator) CalculateEnergyConsumption(span common.Span) (float64, string, string, string, int64, int64) {
	dbStatement := ""
	database := ""
	connectionString := ""
	parameters := make([]any, 0)

	for _, attr := range span.Attributes {
		if attr.Key == "db.name" && attr.Value.StringValue != nil {
			database = *attr.Value.StringValue
		} else if attr.Key == "db.connection_string" && attr.Value.StringValue != nil {
			connectionString = *attr.Value.StringValue
		} else if attr.Key == "db.statement" && attr.Value.StringValue != nil {
			dbStatement = *attr.Value.StringValue
		} else if strings.HasPrefix(attr.Key, "db.query.parameter.") {
			if attr.Value.StringValue != nil {
				parameters = append(parameters, *attr.Value.StringValue)
			} else if attr.Value.IntValue != nil {
				parameters = append(parameters, *attr.Value.IntValue)
			} else if attr.Value.DoubleValue != nil {
				parameters = append(parameters, *attr.Value.DoubleValue)
			} else if attr.Value.BoolValue != nil {
				parameters = append(parameters, *attr.Value.BoolValue)
			} else {
				parameters = append(parameters, "null")
			}
		}
	}
	if dbStatement == "" {
		return 0.0, "", "", "", span.StartTimeUnixNano, span.EndTimeUnixNano
	}
	if len(parameters) == 0 {
		span.Attributes = append(span.Attributes, common.Attribute{
			Key: "db.fullstatement",
			Value: common.Value{
				StringValue: &dbStatement,
			},
		})
		return d.getEnergyConsumption(span.StartTimeUnixNano, span.EndTimeUnixNano), dbStatement, database, connectionString, span.StartTimeUnixNano, span.EndTimeUnixNano
	}

	fullStatement := dbStatement
	re := regexp.MustCompile(`\?`)
	paramIndex := 0

	fullStatement = re.ReplaceAllStringFunc(fullStatement, func(match string) string {
		if paramIndex >= len(parameters) {
			return match
		}

		param := parameters[paramIndex]
		paramIndex++

		switch v := param.(type) {
		case string:
			return fmt.Sprintf("\"%s\"", v)
		case int64, float64, bool:
			return fmt.Sprintf("%v", v)
		default:
			return fmt.Sprintf("%v", v)
		}
	})

	span.Attributes = append(span.Attributes, common.Attribute{
		Key: "db.fullstatement",
		Value: common.Value{
			StringValue: &fullStatement,
		},
	})

	return d.getEnergyConsumption(span.StartTimeUnixNano, span.EndTimeUnixNano+1e9), fullStatement, database, connectionString, span.StartTimeUnixNano, span.EndTimeUnixNano
}

func (d *DatabaseEnergyCalculator) getEnergyConsumption(startTime, endTime int64) float64 {
	// Fetch with ±2s padding to ensure we capture all relevant traces
	const pad = int64(1 * time.Second)
	paddedStart := startTime - pad
	paddedEnd := endTime + pad

	traces, err := d.importer.GetDatabasePowerTraces(paddedStart, paddedEnd)
	if err != nil {
		return 0.0
	}

	totalEnergyJ := 0.0

	for _, tr := range traces {
		span := tr.ScopeSpans[0].Spans[0]

		// Skip if no overlap with the query window
		if endTime <= span.StartTimeUnixNano || startTime >= span.EndTimeUnixNano {
			continue
		}

		// Compute overlap [max(starts), min(ends)]
		overlapStart := max(span.StartTimeUnixNano, startTime)
		overlapEnd := min(span.EndTimeUnixNano, endTime)

		overlapNs := overlapEnd - overlapStart
		// Conversion: mW * ns -> kWh = (mW * ns) / (1000 mW/W * 1e9 ns/s * 3600 s/h)
		totalEnergyJ += d.getPowerValue(span) * float64(overlapNs) / 3.6e15
	}

	return totalEnergyJ
}

func (d *DatabaseEnergyCalculator) getPowerValue(span common.Span) float64 {
	for _, attr := range span.Attributes {
		if attr.Key == "power" {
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
