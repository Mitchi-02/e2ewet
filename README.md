# Energy Traceability System

A comprehensive distributed system for monitoring, calculating, and analyzing energy consumption across web applications, backend services, and database operations using OpenTelemetry and distributed tracing.

## Overview

The Energy Traceability System provides end-to-end energy consumption monitoring by instrumenting different layers of your application stack:

-   **Frontend Energy Monitoring**: Browser-based power consumption tracking.
-   **Backend Energy Instrumentation**: Java application resource monitoring with carbon emissions data.
-   **Database Energy Tracking**: Process-level power consumption monitoring for database operations.
-   **User Interaction Tracing**: Frontend user action instrumentation and correlation.
-   **Energy Analysis Engine**: Sophisticated algorithms for correlating traces with energy consumption.
-   **Telemetry Infrastructure**: Complete OpenTelemetry collection and storage pipeline.

## Architecture

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                           Energy Traceability System                            │
├─────────────────────────────────────────────────────────────────────────────────┤
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────┐ │
│  │ Frontend        │  │ Frontend        │  │ Backend         │  │ Database    │ │
│  │ Energy Agent    │  │ Interactions    │  │ Java Agent      │  │ Power       │ │
│  │ (Browser Ext)   │  │ Agent (Web Lib) │  │ (OTel + CCF)    │  │ Monitor     │ │
│  └─────────────────┘  └─────────────────┘  └─────────────────┘  └─────────────┘ │
│           │                     │                     │                │        │
│           └─────────────────────┼─────────────────────┼────────────────┘        │
│                                 │                     │                         │
│  ┌───────────────────────────────────────────────────────────────────────────┐  │
│  │                    Telemetry Backend                                      │  │
│  │  ┌─────────────────────────────────────────────────────────────────────┐  │  │
│  │  │ OpenTelemetry Collector                                             │  │  │
│  │  │ ├─ Receivers (HTTP/gRPC)                                            │  │  │
│  │  │ ├─ Processors (Batch, Memory Limiter)                               │  │  │
│  │  │ └─ Exporters (Elasticsearch, Jaeger)                                │  │  │
│  │  └─────────────────────────────────────────────────────────────────────┘  │  │
│  │  ┌──────────────────┐    ┌──────────────────┐                             │  │
│  │  │ Elasticsearch    │    │ Jaeger           │                             │  │
│  │  │ + Kibana         │    │ (Alternative)    │                             │  │
│  │  └──────────────────┘    └──────────────────┘                             │  │
│  └───────────────────────────────────────────────────────────────────────────┘  │
│                                         │                                       │
│  ┌─────────────────────────────────────────────────────────────────────────┐    │
│  │                 Energy Analysis Core                                    │    │
│  │  ┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐      │    │
│  │  │ Fine-Grained    │    │ Coarse-Grained  │    │ Frontend        │      │    │
│  │  │ Orchestrator    │    │ Orchestrator    │    │ Mapper          │      │    │
│  │  └─────────────────┘    └─────────────────┘    └─────────────────┘      │    │
│  │  ┌─────────────────┐    ┌─────────────────┐                             │    │
│  │  │ Backend Energy  │    │ Database Energy │                             │    │
│  │  │ Calculator      │    │ Calculator      │                             │    │
│  │  └─────────────────┘    └─────────────────┘                             │    │
│  └─────────────────────────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────────────────────┘
```

## Components

### 🌐 Frontend Energy Agent

**Location**: `frontend-energy-agent/`

A Firefox browser extension that captures power consumption metrics and user interactions.

**Features:**

-   Real-time power consumption monitoring.
-   OpenTelemetry trace generation.
-   User interaction instrumentation.
-   Energy profiling integration.

**Platform Support:**

-   ✅ macOS Apple Silicon (per-process metrics).
-   ⚠️ Intel Windows 11 (system-wide metrics).
-   ❌ Other platforms (limited support).

### 🔧 Frontend Interactions Agent

**Location**: `frontend-interactions-agent/`

A TypeScript OpenTelemetry instrumentation agent for capturing user interactions in web applications.

**Features:**

-   User interaction event capture (clicks, scrolls, forms, etc.).
-   Custom span attributes (user ID, session ID).
-   OTLP export to collectors.
-   Dynamic configuration via CLI or environment.

### ☕ Backend Agent (Java)

**Location**: `backend-agent/`

Java OpenTelemetry extension that enhances backend traces with resource consumption and carbon emissions data.

**Features:**

-   CPU, memory, disk, and network usage monitoring.
-   Carbon emissions calculations using Cloud Carbon Footprint coefficients.
-   Platform-specific resource collection (Windows, Linux, macOS).
-   JVM-specific optimizations (HotSpot, OpenJDK, IBM).
-   Automatic span enhancement with energy attributes.

**Carbon Emissions Attributes:**

-   CPU power consumption (min/max watts).
-   Memory, storage, network energy per GB/minute.
-   Embodied emissions per minute.
-   Power Usage Effectiveness (PUE).
-   Grid Emissions Factor (GEF).

### 🗄️ Database Agent (Go)

**Location**: `database-agent/`

Go-based agent that monitors database process power consumption using macOS powermetrics.

**Features:**

-   Real-time process monitoring via powermetrics.
-   CPU and GPU power consumption tracking.
-   Per-process power calculation and allocation.
-   OpenTelemetry trace export.
-   Graceful shutdown and signal handling.

### 🧠 Energy Analysis Core (Go)

**Location**: `core-traceability-server/`

HTTP service that correlates distributed traces with energy consumption data to provide comprehensive analysis.

**Features:**

-   **Coarse-grained analysis**: Total energy consumption for user sessions.
-   **Fine-grained analysis**: Energy breakdown per user interaction and HTTP request.
-   **Energy correlation**: Maps user events to backend and database operations.
-   **Multi-source data**: Integrates frontend, backend, and database energy data.
-   **REST API**: RESTful endpoints with OpenAPI documentation.

**API Endpoints:**

-   `POST /coarse-grained/{traceId}` - Session-level energy analysis.
-   `POST /fine-grained/{traceId}` - Detailed interaction-level analysis.
-   `GET /api-docs` - Interactive Swagger documentation.

### 📊 Telemetry Backend

**Location**: `telemetry-backend/`

Complete OpenTelemetry infrastructure for trace collection, processing, and storage.

**Components:**

-   **OpenTelemetry Collector**: Receives, processes, and exports traces.
-   **Elasticsearch + Kibana**: Primary storage and visualization.
-   **Jaeger**: Alternative tracing backend.
-   **Docker Compose**: Complete infrastructure setup.

## Quick Start

### 1. Start Telemetry Infrastructure

```bash
cd telemetry-backend
docker-compose up -d
```

This starts:

-   OpenTelemetry Collector (ports 4317, 4318)
-   Elasticsearch (port 9200)
-   Kibana (port 5601)
-   Jaeger (port 16686)

### 2. Start Energy Analysis Core

```bash
cd system
go run main.go
```

Access API documentation at: http://localhost:8080/api-docs

### 3. Setup Frontend Agents

**Energy Agent (Browser Extension):**

```bash
cd frontend-energy-agent
npm install
npm run build
# Load extension in Firefox from dist/ directory
```

**Interactions Agent (Web Library):**

```bash
cd frontend-interactions-agent/agent
npm install
npm run build
# Include generated bundle in your web application
```

### 4. Setup Backend Agent

```bash
cd backend-agent
./mvnw clean package

# Use with your Java application
java -javaagent:opentelemetry-javaagent.jar \
  -Dotel.javaagent.extensions=target/bl.greenit.java-otel-energy-extension.jar \
  -Dotel.exporter.otlp.endpoint=http://localhost:4318 \
  -jar your-app.jar
```

### 5. Setup Database Agent

```bash
cd database-agent
go build -o database-agent

# Run with sudo (required for powermetrics on macOS)
sudo ./database-agent
```

## Configuration

### Environment Variables

**Energy Analysis Core:**

```bash
# Application
APP_PORT=8080

# OpenTelemetry
OTEL_SERVICE_NAME=energy-traceability-system
OTEL_SERVICE_VERSION=1.0.0

# Elasticsearch
ELASTIC_API_KEY=""
ELASTIC_INDEX=green-it
TELEMETRY_BACKEND_GET_URL=http://localhost:9200/green-it/_search
TELEMETRY_BACKEND_POST_URL=http://localhost:9200/_bulk

# Jaeger (Alternative)
TELEMETRY_FRONTEND_SERVICE_NAME=green-it-frontend
TELEMETRY_BACKEND_SERVICE_NAME=green-it-backend
TELEMETRY_DATABASE_SERVICE_NAME=green-it-database

```

**Backend Agent:**

```bash
# Resource Monitoring
-Dbl.greenit.log.cpu.demand=true
-Dbl.greenit.log.heap.demand=true
-Dbl.greenit.log.disk.demand=true
-Dbl.greenit.log.network.demand=true

# Cloud Provider for Carbon Footprint
-Dbl.greenit.cloud.provider=aws
-Dbl.greenit.cloud.provider.region=us-east-1
-Dbl.greenit.cloud.provider.instance.type=m5.large
```

**Database Agent:**

```bash
# OpenTelemetry Endpoint
OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318/v1/traces
OTEL_SERVICE_NAME=database-agent

# Process Monitoring
SAMPLE_RATE=1000ms
PIDS=1234,5678  # Target process IDs
```

## Energy Analysis Capabilities

### 1. Coarse-Grained Analysis

Provides total energy consumption for complete user sessions:

-   Frontend energy from user interactions.
-   Backend energy from HTTP requests and processing.
-   Database energy from query execution.
-   Total session energy footprint.

### 2. Fine-Grained Analysis

Detailed breakdown per user interaction:

-   Energy per click, scroll, form submission.
-   HTTP request energy correlation.
-   Database query energy attribution.
-   Real-time energy monitoring.

### 3. Carbon Footprint Calculation

Comprehensive carbon emissions tracking:

-   CPU power consumption modeling.
-   Memory, storage, network energy costs.
-   Cloud provider carbon coefficients.
-   Grid emissions factors.
-   Embodied emissions calculation.

## Development

### Prerequisites

-   **Go 1.21+** (system, database-agent).
-   **Java 21+** (backend-agent).
-   **Node.js 20+** (frontend agents).
-   **Docker & Docker Compose** (telemetry infrastructure).
-   **macOS** (for power monitoring features).

### Building All Components

```bash
# Backend Agent
cd backend-agent && ./mvnw clean package

# Database Agent
cd database-agent && go build

# Energy Analysis Core
cd system && go build

# Frontend Energy Agent
cd frontend-energy-agent && npm install && npm run build

# Frontend Interactions Agent
cd frontend-interactions-agent/agent && npm install && npm run build
```

### Testing

```bash
# Test the energy analysis API
curl -X POST "http://localhost:8080/coarse-grained/trace-123" \
  -H "Content-Type: application/json" \
  -d '{"userId": "user-456"}'

# Fine-grained analysis
curl -X POST "http://localhost:8080/fine-grained/trace-123" \
  -H "Content-Type: application/json" \
  -d '{"userId": "user-456", "userEvents": ["click", "scroll"]}'
```

## Platform Support

| Platform            | Frontend Energy | Backend Agent | Database Agent | System Core |
| ------------------- | --------------- | ------------- | -------------- | ----------- |
| macOS Apple Silicon | ✅ Full         | ✅ Full       | ✅ Full        | ✅ Full     |
| macOS Intel         | ❌ Limited      | ✅ Full       | ✅ Full        | ✅ Full     |
| Windows 11 Intel    | ⚠️ System-wide  | ✅ Full       | ❌ No          | ✅ Full     |
| Linux               | ❌ No           | ✅ Full       | ❌ No          | ✅ Full     |

## Monitoring & Observability

-   **Kibana Dashboard**: http://localhost:5601 (trace visualization).
-   **Jaeger UI**: http://localhost:16686 (distributed tracing).
-   **API Documentation**: http://localhost:8080/api-docs (energy analysis API).
-   **Health Checks**: Built into all components.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Implement your changes
4. Add tests where applicable
5. Submit a pull request

## License

This project is licensed under the Apache License 2.0. See individual component directories for specific license information.

## Support

For questions and support:

-   Check component-specific READMEs for detailed documentation.
-   Review API documentation at `/api-docs`.
-   Examine configuration examples in each component directory.
