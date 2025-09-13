export const OtelConfig = {
    collectorEndPoint:
        import.meta.env.VITE_OTEL_COLLECTOR_ENDPOINT ??
        "http://localhost:4318/v1/traces",
    frontendService:
        import.meta.env.VITE_OTEL_FRONTEND_SERVICE ?? "green-it-frontend",
    targetUrl: import.meta.env.VITE_OTEL_TARGET_URL ?? "http://localhost:4200",
    serviceVersion: import.meta.env.VITE_OTEL_SERVICE_VERSION ?? "1.0.0",
    telemetrySdkLanguage:
        import.meta.env.VITE_OTEL_TELEMETRY_SDK_LANGUAGE ?? "extensionjs",
    telemetrySdkName:
        import.meta.env.VITE_OTEL_TELEMETRY_SDK_NAME ?? "frontend-energy-agent",
    telemetrySdkVersion:
        import.meta.env.VITE_OTEL_TELEMETRY_SDK_VERSION ?? "1.0.0",
    scopeName:
        import.meta.env.VITE_OTEL_SCOPE_NAME ??
        "@frontend-energy-agent/instrumentation-energy",
    scopeVersion: import.meta.env.VITE_OTEL_SCOPE_VERSION ?? "1.0.0",
    traceabilityBaseUrl:
        import.meta.env.VITE_TRACEABILITY_BASE_URL ?? "http://localhost:8080",
    timeout: Number(import.meta.env.VITE_TRACEABILITY_TIMEOUT ?? "40"), // time to wait before triggering the traceability API
};
