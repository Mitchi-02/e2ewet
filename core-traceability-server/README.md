# Energy Traceability Core

A Go-based HTTP service that calculates and traces energy consumption across frontend, backend, and database operations using distributed tracing data.

## Overview

The Energy Traceability Core processes distributed traces to provide energy consumption analysis at different granularities:

-   **Coarse-grained analysis**: Total energy consumption for each layer.
-   **Fine-grained analysis**: Energy breakdown per user interaction and HTTP request and database query.

## Architecture

The system consists of several components:

### Core Components

-   **Orchestrators**: Handle coarse-grained and fine-grained energy analysis workflows.
-   **Backend Energy Calculator**: Computes the energy consumed for each HTTP request.
-   **Database Energy Calculator**: Computes the energy consumed for each database query.
-   **Frontend Mapper**: Maps user interactions to energy consumption and HTTP requests.
-   **Importers**: Retrieve trace data from observability backends (Elasticsearch, Jaeger).
-   **Exporters**: Store enriched trace data with energy metrics.

### Energy Calculation

The system calculates energy consumption across three layers:

1. **Frontend Energy**: Based on user interactions and browser activity.
2. **Backend Energy**: CPU, memory, and network usage from server traces.
3. **Database Energy**: Query execution.

## API Documentation

Complete API documentation is available via OpenAPI/Swagger specification at:

**Interactive Documentation:** [http://localhost:8080/api-docs](http://localhost:8080/api-docs)

The API provides two main endpoints:

-   `POST /coarse-grained/{traceId}` - Returns total energy consumption for complete user sessions.
-   `POST /fine-grained/{traceId}` - Returns energy breakdown per user interaction and HTTP request.

Visit the interactive documentation for detailed request/response schemas, examples, and the ability to test the API directly.

## Configuration

Environment variables:

```bash
# Copy the example environment file
cp .env.example .env
```

### Application Configuration

-   `APP_PORT`: Server port (default: "8080")
-   `STORAGE`: STORAGE type (default: "elasticsearch")

### OpenTelemetry Configuration

-   `OTEL_SERVICE_NAME`: OpenTelemetry service name (default: "energy-traceability-system").
-   `OTEL_SERVICE_VERSION`: Service version for telemetry (default: "1.0.0").
-   `OTEL_TELEMETRY_SDK_LANGUAGE`: SDK language (default: "go").
-   `OTEL_TELEMETRY_SDK_NAME`: SDK name (default: "energy-traceability-system").
-   `OTEL_TELEMETRY_SDK_VERSION`: SDK version (default: "1.0.0").
-   `OTEL_SCOPE_NAME`: Scope name (default: "energy-traceability-system").
-   `OTEL_SCOPE_VERSION`: Scope version (default: "1.0.0").
-   `OTEL_SPAN_NAME`: Span name (default: "energy-traceability-span").

### Elasticsearch Configuration

-   `ELASTIC_API_KEY`: Elasticsearch API key (default: "").
-   `ELASTIC_INDEX`: Elasticsearch index name (default: "green-it").
-   `TELEMETRY_BACKEND_GET_URL`: Elasticsearch search URL (default: "http://localhost:9200/green-it/\_search").
-   `TELEMETRY_BACKEND_POST_URL`: Elasticsearch bulk URL (default: "http://localhost:9200/\_bulk").

### Jaeger Configuration (Alternative Backend)

-   `TELEMETRY_FRONTEND_SERVICE_NAME`: Frontend service name in Jaeger (default: "green-it-frontend").
-   `TELEMETRY_BACKEND_SERVICE_NAME`: Backend service name in Jaeger (default: "green-it-backend").
-   `TELEMETRY_DATABASE_SERVICE_NAME`: Database service name in Jaeger (default: "green-it-database").
-   `TELEMETRY_BACKEND_GET_URL`: Jaeger query URL (default: "localhost:16685").
-   `TELEMETRY_BACKEND_POST_URL`: Jaeger traces URL (default: "http://localhost:4320/v1/traces").

## Dependencies

-   **Elasticsearch**: Trace data storage and retrieval.
-   **Jaeger**: Alternative trace backend (currently commented out).
-   **OpenTelemetry**: Distributed tracing standards.

## Importers and Exporters Configuration

The backend for importers and exporters is controlled by the `STORAGE` environment variable:

-   `STORAGE=elasticsearch` (default): Uses **Elasticsearch importer and exporter**.
-   `STORAGE=jaeger`: Uses **Jaeger importer and exporter**.

The application in `main.go` reads the `STORAGE` environment variable to determine which backend to use at runtime.

### Alternative Backend Options

You can implement your own importer and exporter interfaces and use them in `main.go` for integration with other observability backends.

To switch between backends, set the `STORAGE` environment variable and ensure the corresponding importer and exporter are initialized in the `main.go` file according to your preferred observability stack.

## Usage

1. **Start the service:**

    ```bash
    go run .
    ```

2. **Access API documentation:**

    Open [http://localhost:8080/api-docs](http://localhost:8080/api-docs) in your browser for interactive API documentation.

3. **Send energy analysis requests:**

    ```bash
    # Coarse-grained analysis
    curl -X POST "http://localhost:8080/coarse-grained/trace-123" \
      -H "Content-Type: application/json" \
      -d '{"userId": "user-456"}'

    # Fine-grained analysis
    curl -X POST "http://localhost:8080/fine-grained/trace-123" \
      -H "Content-Type: application/json" \
      -d '{"userId": "user-456", "userEvents": ["click", "scroll"]}'
    ```
