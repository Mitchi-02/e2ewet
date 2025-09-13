package backendenergycalculator

import (
	"core-traceability-server/pkg/common"
)

type BackendEnergyCalculator struct {
}

func NewBackendEnergyCalculator() *BackendEnergyCalculator {
	return &BackendEnergyCalculator{}
}

func (b *BackendEnergyCalculator) CalculateEnergyConsumption(trace common.Trace) (float64, string, string, string, int64) {
	startTime := float64(trace.ScopeSpans[0].Spans[0].StartTimeUnixNano) / 1e6 // from ns to ms
	endTime := float64(trace.ScopeSpans[0].Spans[0].EndTimeUnixNano) / 1e6     // from ns to ms

	httpMethod := ""
	httpUrl := ""
	httpRoute := ""

	var cpuStartTime, cpuEndTime, maxWatts, minWatts, cpuUtilization, pue, memoryStartBytes, memoryEndBytes, memoryEnergyPerGbPerMinute, networkReadStartBytes, networkReadEndBytes, networkWriteStartBytes, networkWriteEndBytes, networkEnergyPerGbPerMinute, diskReadStartBytes, diskReadEndBytes, diskWriteStartBytes, diskWriteEndBytes, diskEnergyPerGbPerMinute float64

	for _, attr := range trace.ScopeSpans[0].Spans[0].Attributes {
		switch attr.Key {
		case "bl.greenit.startcputime":
			cpuStartTime = b.getFloatValue(attr.Value)
		case "bl.greenit.endcputime":
			cpuEndTime = b.getFloatValue(attr.Value)
		case "bl.greenit.emissions.cpu.power.max":
			maxWatts = b.getFloatValue(attr.Value)
		case "bl.greenit.emissions.cpu.power.min":
			minWatts = b.getFloatValue(attr.Value)
		case "bl.greenit.emissions.pue":
			pue = b.getFloatValue(attr.Value)
		case "bl.greenit.startheapbyteallocation":
			memoryStartBytes = b.getFloatValue(attr.Value)
		case "bl.greenit.endheapbyteallocation":
			memoryEndBytes = b.getFloatValue(attr.Value)
		case "bl.greenit.emissions.memory.energy.gb.minute":
			memoryEnergyPerGbPerMinute = b.getFloatValue(attr.Value)
		case "bl.greenit.startnetworkreaddemand":
			networkReadStartBytes = b.getFloatValue(attr.Value)
		case "bl.greenit.endnetworkreaddemand":
			networkReadEndBytes = b.getFloatValue(attr.Value)
		case "bl.greenit.startnetworkwritedemand":
			networkWriteStartBytes = b.getFloatValue(attr.Value)
		case "bl.greenit.endnetworkwritedemand":
			networkWriteEndBytes = b.getFloatValue(attr.Value)
		case "bl.greenit.emissions.network.energy.gb.minute":
			networkEnergyPerGbPerMinute = b.getFloatValue(attr.Value)
		case "bl.greenit.startdiskreaddemand":
			diskReadStartBytes = b.getFloatValue(attr.Value)
		case "bl.greenit.enddiskreaddemand":
			diskReadEndBytes = b.getFloatValue(attr.Value)
		case "bl.greenit.startdiskwritedemand":
			diskWriteStartBytes = b.getFloatValue(attr.Value)
		case "bl.greenit.enddiskwritedemand":
			diskWriteEndBytes = b.getFloatValue(attr.Value)
		case "bl.greenit.emissions.storage.energy.gb.minute":
			diskEnergyPerGbPerMinute = b.getFloatValue(attr.Value)
		case "http.request.method":
			httpMethod = b.getStringValue(attr.Value)
		case "url.path":
			httpUrl = b.getStringValue(attr.Value)
		case "http.route":
			httpRoute = b.getStringValue(attr.Value)
		}
	}

	cpuUtilization = 0.5 // CCF default value

	cpuEnergy := b.calculateCpuEnergu(cpuStartTime, cpuEndTime, maxWatts, minWatts, cpuUtilization, pue)
	memoryEnergy := b.calculateMemoryEnergy(memoryStartBytes, memoryEndBytes, startTime, endTime, memoryEnergyPerGbPerMinute)
	networkEnergy := b.calculateNetworkEnergy(networkReadStartBytes, networkReadEndBytes, networkWriteStartBytes, networkWriteEndBytes, startTime, endTime, networkEnergyPerGbPerMinute)
	diskEnergy := b.calculateDiskEnergy(diskReadStartBytes, diskReadEndBytes, diskWriteStartBytes, diskWriteEndBytes, startTime, endTime, diskEnergyPerGbPerMinute)

	totalEnergy := cpuEnergy + memoryEnergy + networkEnergy + diskEnergy // in kWh

	return totalEnergy, httpMethod, httpUrl, httpRoute, trace.ScopeSpans[0].Spans[0].StartTimeUnixNano

}

func (b *BackendEnergyCalculator) calculateCpuEnergu(cpuStartTime, cpuEndTime, maxWatts, minWatts, cpuUtilization, pue float64) float64 {

	duration := cpuEndTime - cpuStartTime // in ns
	if duration <= 0 {
		return 0
	}

	duration = duration / 3600000000000 // convert ns to hours

	power := minWatts + cpuUtilization*(maxWatts-minWatts) // in watts

	return (power * duration * pue) / 1000 // in kWh
}

func (b *BackendEnergyCalculator) calculateMemoryEnergy(memoryStartBytes, memoryEndBytes, startTime, endTime, memoryEnergyPerGbPerMinute float64) float64 {

	duration := endTime - startTime // in ms
	if duration <= 0 {
		return 0
	}

	duration = duration / 60000 // convert ms to minutes

	memoryUsage := (memoryEndBytes - memoryStartBytes) / (1024 * 1024 * 1024) // convert bytes to GB

	return memoryUsage * duration * memoryEnergyPerGbPerMinute // in kWh
}

func (b *BackendEnergyCalculator) calculateNetworkEnergy(networkReadStartBytes, networkReadEndBytes, networkWriteStartBytes, networkWriteEndBytes, startTime, endTime, networkEnergyPerGbPerMinute float64) float64 {
	duration := endTime - startTime // in ms
	if duration <= 0 {
		return 0
	}

	duration = duration / 60000 // convert ms to minutes

	networkUsage := ((networkReadEndBytes - networkReadStartBytes) + (networkWriteEndBytes - networkWriteStartBytes)) / (1024 * 1024 * 1024) // convert bytes to GB

	return networkUsage * duration * networkEnergyPerGbPerMinute // in kWh
}

func (b *BackendEnergyCalculator) calculateDiskEnergy(diskReadStartBytes, diskReadEndBytes, diskWriteStartBytes, diskWriteEndBytes, startTime, endTime, diskEnergyPerGbPerMinute float64) float64 {
	duration := endTime - startTime // in ms
	if duration <= 0 {
		return 0
	}

	duration = duration / 60000 // convert ms to minutes

	diskUsage := ((diskReadEndBytes - diskReadStartBytes) + (diskWriteEndBytes - diskWriteStartBytes)) / (1024 * 1024 * 1024) // convert bytes to GB

	return diskUsage * duration * diskEnergyPerGbPerMinute // in kWh
}

func (b *BackendEnergyCalculator) getFloatValue(value common.Value) float64 {
	if value.DoubleValue != nil {
		return *value.DoubleValue
	}
	if value.IntValue != nil {
		return float64(*value.IntValue)
	}
	return 0.0
}

func (b *BackendEnergyCalculator) getStringValue(value common.Value) string {
	if value.StringValue != nil {
		return *value.StringValue
	}
	return ""
}
