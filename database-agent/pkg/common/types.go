package common

type ExportDto struct {
	PIDs       []string
	Names      []string
	StartTime  int64  // in nanoseconds
	EndTime    int64  // in nanoseconds
	SampleRate string // in ms
	TotalPower float64
	CPUPower   float64
	GPUPower   float64
}

type Exporter interface {
	Export(data ExportDto) error
}

type ProcessDto struct {
	PID     string
	CPUTime float64
	GPUTime float64
}

type SampleDto struct {
	Processes     []ProcessDto
	StartTime     int64 //in nanoseconds
	EndTime       int64 //in nanoseconds
	TotalCPUTime  float64
	TotalGPUTime  float64
	TotalCPUPower float64
	TotalGPUPower float64
}

type SampleParser interface {
	Parse(output string) (SampleDto, error)
}

type SamplePowerCalculator interface {
	CalculatePower(sample SampleDto) ExportDto
}

type Command interface {
	Execute() error
}
