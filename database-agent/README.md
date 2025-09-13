# Process Energy Agent

A Go application that monitors power consumption of specific processes using macOS `powermetrics` and exports the data as OpenTelemetry traces.

## Features

-   Monitor CPU and GPU power usage for target processes.
-   Support monitoring by process IDs (PIDs) or process names.
-   Parse powermetrics output in real-time.
-   Calculate power consumption based on process usage percentage.
-   Export telemetry data to OpenTelemetry collectors.
-   Optional CSV file output for local data storage.
-   Configurable sample rates and target processes.

1. **Process Monitoring**: The application starts the macOS `powermetrics` command with specific arguments to monitor CPU and GPU power consumption.

2. **Real-time Parsing**: It reads the powermetrics output line by line, parsing sample blocks that contain process information and power data.

3. **Data Extraction**: For each sample period, it extracts:

    - CPU and GPU usage time for target processes.
    - Total system CPU and GPU power consumption.
    - Sample timing information.

4. **Power Calculation**: It calculates the actual power consumption for each monitored process by:

    - Computing the percentage of total CPU/GPU usage for each process.
    - Applying this percentage to the total system power consumption.
    - Combining CPU and GPU power for total process power.

5. **Telemetry Export**: The calculated power data is formatted as OpenTelemetry spans and sent to the configured collector endpoint via HTTP.

6. **Graceful Shutdown**: The application handles termination signals by cleanly stopping the powermetrics process and processing any remaining data.

## Requirements

-   macOS with Apple Silicon (requires `powermetrics` command).
-   Go 1.24.3 or later.
-   Root privileges or sudo access (for powermetrics).

## Installation

```bash
cd process-energy-agent
go mod download
go run .
```

## Configuration

Create a `.env` file in the project root:

```bash
# Copy the example environment file
cp .env.example .env
```

```env
POWERMETRICS_SAMPLE_RATE=1000
POWERMETRICS_TARGET_PIDS=1234,5678
POWERMETRICS_TARGET_NAMES=postgres,mysql
POWERMETRICS_OUTPUT_FILE=results.csv
OTEL_ENDPOINT=http://localhost:4318/v1/traces
OTEL_SERVICE_NAME=green-it-process
OTEL_SERVICE_VERSION=1.0.0
```

### Environment Variables

| Variable                      | Default                           | Description                                              |
| ----------------------------- | --------------------------------- | -------------------------------------------------------- |
| `POWERMETRICS_SAMPLE_RATE`    | `1000`                            | Sample rate in milliseconds (minimum 1000ms recommended) |
| `POWERMETRICS_TARGET_PIDS`    | `""`                              | Comma-separated list of process IDs to monitor           |
| `POWERMETRICS_TARGET_NAMES`   | `""`                              | Comma-separated list of process names to monitor         |
| `POWERMETRICS_OUTPUT_FILE`    | `""`                              | Optional CSV file path for local data storage            |
| `OTEL_ENDPOINT`               | `http://localhost:4318/v1/traces` | OpenTelemetry collector endpoint                         |
| `OTEL_SERVICE_NAME`           | `green-it-process`                | Service name for telemetry                               |
| `OTEL_SERVICE_VERSION`        | `1.0.0`                           | Service version                                          |
| `OTEL_TELEMETRY_SDK_LANGUAGE` | `go`                              | SDK language identifier                                  |
| `OTEL_TELEMETRY_SDK_NAME`     | `process-energy-agent`            | SDK name                                                 |
| `OTEL_TELEMETRY_SDK_VERSION`  | `1.0.0`                           | SDK version                                              |
| `OTEL_SCOPE_NAME`             | `process-energy-agent`            | Telemetry scope name                                     |
| `OTEL_SCOPE_VERSION`          | `1.0.0`                           | Telemetry scope version                                  |
| `OTEL_SPAN_NAME`              | `process-power`                   | Span name for traces                                     |

### Sample Rate Recommendations

**Minimum recommended sample rate: 1000ms (1 second)**

Due to powermetrics timestamp precision limitations, sample rates below 1 second may cause:

-   Overlapping time ranges between consecutive samples.
-   Timing inaccuracies in the output data.
-   Potential data inconsistencies.

For best results:

-   Use 1000ms or higher for reliable data collection.
-   Consider your monitoring requirements vs. data precision needs.
-   Higher sample rates (2000ms+) provide better stability for long-running monitoring.

## Usage

```bash
# Run with sudo (required for powermetrics)
sudo ./process-energy-agent

# Or if running as root
./process-energy-agent
```

The application will:

1. Start monitoring the specified processes (by PID or name).
2. Collect power metrics at the configured sample rate.
3. Calculate power consumption for each process.
4. Export traces to the configured OpenTelemetry endpoint.
5. Optionally save data to a CSV file if configured.

## Architecture

```
├── configs/           # Configuration management
├── pkg/
│   ├── calculator/    # Power calculation logic
│   ├── command/       # Powermetrics command execution
│   ├── common/        # Shared types and interfaces
│   ├── exporters/     # OpenTelemetry exporter
│   └── parser/        # Powermetrics output parser
```

### Components

-   **Command**: Manages powermetrics execution and signal handling.
-   **Parser**: Extracts process data from powermetrics output.
-   **Calculator**: Computes power consumption based on usage percentages.
-   **Exporter**: Sends telemetry data to OpenTelemetry collectors.

## Output Data

Each trace span includes:

-   Process IDs and names being monitored.
-   Total power consumption (CPU + GPU).
-   Separate CPU and GPU power values.
-   Sample rate and timing information.

### CSV Output Format

When `POWERMETRICS_OUTPUT_FILE` is configured, data is also saved to a CSV file with the following columns:

```csv
starttime,endtime,cpu_power,gpu_power,total_power,power_unit
1692550800000000000,1692550800500000000,12.5,8.3,20.8
```

-   **StartTime/EndTime**: Timestamps in nanoseconds.
-   **CPUPower/GPUPower**: Power consumption in milliwatts.
-   **TotalPower**: Combined CPU and GPU power consumption.
