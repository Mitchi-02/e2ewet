/// <reference types="vite/client" />

interface ImportMetaEnv {
    // OpenTelemetry Configuration
    readonly VITE_OTEL_COLLECTOR_ENDPOINT: string;
    readonly VITE_OTEL_FRONTEND_SERVICE: string;
    readonly VITE_OTEL_TARGET_URL: string;
    readonly VITE_OTEL_SERVICE_VERSION: string;
    readonly VITE_OTEL_TELEMETRY_SDK_LANGUAGE: string;
    readonly VITE_OTEL_TELEMETRY_SDK_NAME: string;
    readonly VITE_OTEL_TELEMETRY_SDK_VERSION: string;
    readonly VITE_OTEL_SCOPE_NAME: string;
    readonly VITE_OTEL_SCOPE_VERSION: string;

    // Traceability System Configuration
    readonly VITE_TRACEABILITY_BASE_URL: string;
    readonly VITE_TRACEABILITY_TIMEOUT: string;
}

interface ImportMeta {
    readonly env: ImportMetaEnv;
}
