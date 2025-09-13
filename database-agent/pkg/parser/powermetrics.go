package parser

import (
	"process-energy-agent/pkg/common"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

var (
	reHeader      = regexp.MustCompile(`^\*\*\* Sampled system activity \((.+?)\) \(([\d.]+)ms elapsed\) \*\*\*$`)
	reDomainPower = regexp.MustCompile(`^(CPU|GPU) Power:\s+(\d+)\s+mW`)
)

type PowerMetricsParser struct {
	pids  []string
	names []string
}

func NewPowerMetricsParser(pids, names []string) *PowerMetricsParser {
	return &PowerMetricsParser{
		pids:  pids,
		names: names,
	}
}

func (p *PowerMetricsParser) Parse(output string) (common.SampleDto, error) {
	lines := strings.Split(output, "\n")

	out := common.SampleDto{
		Processes:     []common.ProcessDto{},
		TotalCPUTime:  0.0,
		TotalGPUTime:  0.0,
		TotalCPUPower: 0.0,
		TotalGPUPower: 0.0,
	}

	inTasks := false

	for _, raw := range lines {
		line := strings.TrimRight(raw, " \t\r")

		if t, d, ok := parseHeader(line); ok {
			out.StartTime = t.UnixNano()
			out.EndTime = out.StartTime + d
			continue
		}

		if strings.HasPrefix(line, "*** Running tasks ***") {
			inTasks = true
			continue
		}
		if strings.HasPrefix(line, "**** Processor usage ****") {
			inTasks = false
			continue
		}

		if inTasks {
			name, pid, cpuMs, gpuMs, ok := parseTaskLine(line)
			if !ok {
				continue
			}
			if name == "ALL_TASKS" {
				out.TotalCPUTime = cpuMs
				out.TotalGPUTime = gpuMs
				continue
			}

			if !slices.Contains(p.pids, pid) && !slices.Contains(p.names, name) {
				continue
			}
			out.Processes = append(out.Processes, common.ProcessDto{
				PID:     pid,
				CPUTime: cpuMs,
				GPUTime: gpuMs,
			})
			continue
		}

		if dom, mw, ok := parseDomainPower(line); ok {
			switch dom {
			case "CPU":
				out.TotalCPUPower = mw
			case "GPU":
				out.TotalGPUPower = mw
			}
			continue
		}
	}

	return out, nil
}

func parseHeader(line string) (time.Time, int64, bool) {
	m := reHeader.FindStringSubmatch(line)
	if m == nil {
		return time.Time{}, 0, false
	}
	t, err := time.Parse("Mon Jan _2 15:04:05 2006 -0700", m[1])

	if err != nil {
		return time.Time{}, 0, false
	}
	elapsedTimeInMs, err := strconv.ParseFloat(m[2], 64)
	if err != nil {
		elapsedTimeInMs = 0
	}
	return t, int64(elapsedTimeInMs * 1e6), true
}

func parseTaskLine(line string) (name, pid string, cpuMs, gpuMs float64, ok bool) {
	parts := strings.Fields(line)
	if len(parts) < 4 {
		return "", "", 0, 0, false
	}
	name = parts[0]
	pid = parts[1]
	var err error
	cpuMs, err = strconv.ParseFloat(parts[2], 64)
	if err != nil {
		return "", "", 0, 0, false
	}
	gpuMs, err = strconv.ParseFloat(parts[len(parts)-1], 64)
	if err != nil {
		return "", "", 0, 0, false
	}
	return name, pid, cpuMs, gpuMs, true
}

func parseDomainPower(line string) (domain string, mW float64, ok bool) {
	m := reDomainPower.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		return "", 0, false
	}
	val, err := strconv.ParseFloat(m[2], 64)
	if err != nil {
		return "", 0, false
	}
	return m[1], val, true
}
