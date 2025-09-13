package calculator

import (
	"process-energy-agent/pkg/common"
)

type PowerCalculator struct {
	pids       []string
	names      []string
	sampleRate string
}

func NewPowerCalculator(
	pids []string, names []string, sampleRate string) *PowerCalculator {
	return &PowerCalculator{
		pids:       pids,
		names:      names,
		sampleRate: sampleRate,
	}
}

func (c *PowerCalculator) CalculatePower(sample common.SampleDto) common.ExportDto {

	totalCPUPower, totalGPUPower := 0.0, 0.0
	for _, proc := range sample.Processes {
		if sample.TotalCPUTime > 0 {
			totalCPUPower += sample.TotalCPUPower * (proc.CPUTime / sample.TotalCPUTime)
		}
		if sample.TotalGPUTime > 0 {
			totalGPUPower += sample.TotalGPUPower * (proc.GPUTime / sample.TotalGPUTime)
		}
	}

	return common.ExportDto{
		PIDs:       c.pids,
		Names:      c.names,
		StartTime:  sample.StartTime,
		EndTime:    sample.EndTime,
		SampleRate: c.sampleRate,
		TotalPower: totalCPUPower + totalGPUPower,
		CPUPower:   totalCPUPower,
		GPUPower:   totalGPUPower,
	}
}
