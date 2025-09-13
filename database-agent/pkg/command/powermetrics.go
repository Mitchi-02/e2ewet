package command

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"process-energy-agent/pkg/common"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type PowerMetricsCommand struct {
	sampleRate  string
	parser      common.SampleParser
	calculator  common.SamplePowerCalculator
	exporter    common.Exporter
	pids        []string
	names       []string
	ctx         context.Context
	lastEndTime int64 // Track last sample's end time to ensure continuity
}

func NewPowerMetricsCommand(
	ctx context.Context,
	sampleRate string,
	pids []string,
	names []string,
	parser common.SampleParser,
	calculator common.SamplePowerCalculator,
	exporter common.Exporter,
) *PowerMetricsCommand {
	return &PowerMetricsCommand{
		ctx:         ctx,
		sampleRate:  sampleRate,
		pids:        pids,
		names:       names,
		parser:      parser,
		calculator:  calculator,
		exporter:    exporter,
		lastEndTime: 0,
	}
}

func (c *PowerMetricsCommand) Execute() error {
	args := []string{
		"--sample-rate", c.sampleRate,
		"--samplers", "tasks,cpu_power",
		"--format", "text",
		"--sample-count", "-1",
		"--show-process-gpu",
	}

	var cmd *exec.Cmd
	if os.Geteuid() == 0 {
		cmd = exec.CommandContext(c.ctx, "powermetrics", args...)
	} else {
		cmd = exec.CommandContext(c.ctx, "sudo", append([]string{"powermetrics"}, args...)...)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}

	go io.Copy(io.Discard, stderr)

	log.Printf("powermetrics started (rate=%sms)", c.sampleRate)

	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-c.ctx.Done():
			_ = cmd.Process.Signal(syscall.SIGTERM)
			timer := time.NewTimer(800 * time.Millisecond)
			defer timer.Stop()
			select {
			case <-done:
				return
			case <-timer.C:
				_ = cmd.Process.Kill()
			}
		case <-done:
			return
		}
	}()

	sc := bufio.NewScanner(stdout)
	buf := make([]byte, 0, 64*1024)
	sc.Buffer(buf, 1024*1024)

	var currentBlock strings.Builder
	inSample := false

	for sc.Scan() {
		select {
		case <-c.ctx.Done():
			return context.Canceled
		default:
		}

		line := sc.Text()

		if strings.HasPrefix(line, "*** Sampled system activity (") {
			if inSample && currentBlock.Len() > 0 {
				if err := c.processSampleBlock(currentBlock.String()); err != nil {
					log.Printf("Error processing sample block: %v", err)
				}
			}
			currentBlock.Reset()
			currentBlock.WriteString(line + "\n")
			inSample = true
			continue
		}

		if inSample {
			currentBlock.WriteString(line + "\n")
		}
	}

	if err := sc.Err(); err != nil && !errors.Is(err, io.EOF) {
		if c.ctx.Err() != nil {
			return context.Canceled
		}
		log.Printf("scanner error: %v", err)
	}

	if inSample && currentBlock.Len() > 0 {
		if err := c.processSampleBlock(currentBlock.String()); err != nil {
			log.Printf("Error processing final sample block: %v", err)
		}
	}

	if c.ctx.Err() != nil {
		return context.Canceled
	}
	if err := cmd.Wait(); err != nil {
		if c.ctx.Err() != nil {
			return context.Canceled
		}
		return err
	}
	return nil
}

func (c *PowerMetricsCommand) processSampleBlock(block string) error {
	rateMs, err := strconv.Atoi(strings.TrimSpace(c.sampleRate))
	if err != nil || rateMs <= 0 {
		return fmt.Errorf("bad sample rate %q", c.sampleRate)
	}

	sample, err := c.parser.Parse(block)

	if err != nil {
		return err
	}

	// Ensure start time continuity: start time should be max(parsed start time, last end time)
	// if c.lastEndTime > 0 && sample.StartTime < c.lastEndTime {
	// 	originalElapsed := sample.EndTime - sample.StartTime
	// 	sample.StartTime = c.lastEndTime + 1
	// 	sample.EndTime = sample.StartTime + originalElapsed
	// }

	// c.lastEndTime = sample.EndTime

	exportData := c.calculator.CalculatePower(sample)

	return c.exporter.Export(exportData)
}
