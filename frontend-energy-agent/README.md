# BL Energy Profiler Extension

## Overview

The Berger-Levrault Energy Profiler extension is a Firefox browser extension that captures real-time energy consumption data from web applications and transmits it to an OpenTelemetry (OTEL) collector for analysis and monitoring. The extension leverages Firefox's built-in Gecko Profiler to collect power metrics and integrates with a traceability system for detailed energy consumption analysis.

**Key Features:**

-   Real-time energy monitoring during web application usage
-   Integration with OpenTelemetry collectors
-   Detailed traceability analysis (coarse-grained and fine-grained)
-   Visual interface with start/stop controls
-   Keyboard shortcuts for quick profiling control
-   In-page toggle button for seamless workflow integration

More details on this extension [here](https://gitlab.forge.berger-levrault.com/bl-drit/bl.drit.experiments/software.engineering/ecodesing/stage-of-ilyas-2025/energy-profiler-extension).

More details on the OTEL integration [here](https://berger-levrault.atlassian.net/wiki/x/a4FJMg).

## Project Structure

```
frontend-energy-agent/
├── src/
│   ├── manifest.json                 # Extension manifest file
│   ├── popup.html                   # Extension popup interface
│   ├── icons/                       # Extension icons for different states
│   │   ├── icon-idle-48.png         # Icon when profiler is idle
│   │   ├── icon-loading-48.png      # Icon when processing data
│   │   └── icon-running-48.png      # Icon when profiler is active
│   ├── scripts/
│   │   ├── background.ts            # Background service worker
│   │   ├── content.ts               # Content script injected into web pages
│   │   ├── popup.ts                 # Popup interface logic
│   │   └── lib/
│   │       ├── constant.ts          # Application constants and configuration
│   │       ├── data-handler.ts      # OTEL trace data processing and API communication
│   │       ├── helpers.ts           # Utility functions and storage management
│   │       ├── render.ts            # UI rendering functions for content script
│   │       ├── traceability-config.ts # OTEL collector and traceability system configuration
│   │       └── types.ts             # TypeScript type definitions
│   └── styles/
│       └── popup.css                # Popup interface styling
├── dist/                            # Build output directory (generated)
├── package.json                     # Project dependencies and scripts
├── tsconfig.json                    # TypeScript configuration
├── vite.config.ts                   # Main Vite build configuration
├── vite.config.content.ts           # Content script build configuration
├── pnpm-lock.yaml                   # Package lock file
└── pnpm-workspace.yaml              # Workspace configuration
```

## Architecture

The extension consists of three main components:

1. **Background Script** (`background.ts`): Manages the Firefox Gecko Profiler, handles start/stop operations, processes energy data, and communicates with OTEL collectors.

2. **Content Script** (`content.ts`): Injected into web pages to provide in-page controls, displays profiling status, and handles user interactions.

3. **Popup Interface** (`popup.ts`): Browser extension popup for controlling the profiler and configuring user events tracking.

## Requirements

### System Requirements

1. **Firefox Browser**: This extension works exclusively with Firefox (minimum version 109.0).
2. **Platform-Specific Power Metrics**:
    - **Windows 11 (Intel-based systems)**: Power metrics recorded for the entire system
    - **macOS (Apple Silicon)**: Power metrics recorded per-process (most accurate)
    - **macOS (Intel-based)**: Power metrics collection not supported
    - **Other platforms**: Power metrics collection may not be supported
3. **Node.js**: Version 20 or higher required for development
4. **Package Manager**: pnpm (recommended) or npm

### Browser Configuration

The extension requires special permissions to access Firefox's Gecko Profiler API. You must configure Firefox before installation:

1. Open Firefox and navigate to `about:config`
2. Search for `extensions.geckoProfiler.acceptedExtensionIds`
3. Add the extension ID: `energy@berger-levrault.com`

## Configuration

### Environment Variables

The extension supports environment-based configuration through Vite environment variables. Create a `.env` file in the project root to customize settings:

```bash
# Copy the example environment file
cp .env.example .env
```

**Available Environment Variables:**

```bash
# OpenTelemetry Configuration
VITE_OTEL_COLLECTOR_ENDPOINT=http://localhost:4318/v1/traces
VITE_OTEL_FRONTEND_SERVICE=green-it-frontend
VITE_OTEL_TARGET_URL=http://localhost:4200
VITE_OTEL_SERVICE_VERSION=1.0.0
VITE_OTEL_TELEMETRY_SDK_LANGUAGE=extensionjs
VITE_OTEL_TELEMETRY_SDK_NAME=frontend-energy-agent
VITE_OTEL_TELEMETRY_SDK_VERSION=1.0.0
VITE_OTEL_SCOPE_NAME=@frontend-energy-agent/instrumentation-energy
VITE_OTEL_SCOPE_VERSION=1.0.0

# Traceability System Configuration
VITE_TRACEABILITY_BASE_URL=http://localhost:8080
VITE_TRACEABILITY_TIMEOUT=40
```

### Configuration File

If environment variables are not set, the extension falls back to default values configured in `src/scripts/lib/traceability-config.ts`. The configuration uses the nullish coalescing operator (`??`) to provide fallbacks:

```typescript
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
    timeout: Number(import.meta.env.VITE_TRACEABILITY_TIMEOUT) || 40,
};
```

### Data Processing Configuration

Customize energy trace building and OTEL span creation in `src/scripts/lib/data-handler.ts` through the `handleProfilerData` function.

### User Events Tracking

The extension supports two types of traceability analysis:

-   **Coarse-grained**: General energy consumption analysis
-   **Fine-grained**: Detailed analysis with specific user events tracking

User events can be configured through the popup interface and are stored in browser local storage.

## Installation

### Step 1: Build the Extension

1. **Install dependencies**:

    ```bash
    pnpm install
    # or
    npm install
    ```

2. **Build the extension**:

    ```bash
    pnpm run build
    # or
    npm run build
    ```

    This creates a `dist` folder containing the compiled extension files.

### Step 2: Load the Extension in Firefox

1. Open Firefox and navigate to `about:debugging#/runtime/this-firefox`
2. Click **Load Temporary Add-on**
3. Navigate to the `dist` folder and select the `manifest.json` file
4. The extension should now appear in your Firefox toolbar

## Usage

### Basic Operation

1. **Start Profiling**:

    - Click the extension icon in the toolbar and use the popup interface
    - Use keyboard shortcut: `Ctrl+Shift+1` (Windows/Linux) or `Cmd+Shift+1` (macOS)
    - Click the in-page toggle button (appears on target web pages)

2. **Stop Profiling**:

    - Click the extension icon and stop from the popup
    - Use keyboard shortcut: `Ctrl+Shift+2` (Windows/Linux) or `Cmd+Shift+2` (macOS)
    - Click the in-page toggle button again

3. **View Results**:
    - Results are automatically sent to the configured OTEL collector
    - Traceability analysis is triggered after a configurable timeout
    - Results can be viewed through your monitoring dashboard

### Extension States

The extension icon changes to indicate the current state:

-   **White circle** (⚪): Idle, ready to start profiling
-   **Green circle** (🟢): Actively profiling energy consumption
-   **Loading** (⏳): Processing data and sending to collectors

### Configuration Options

-   **User Events**: Configure specific user interactions to track through the popup interface
-   **Target URL**: Modify the target application URL in the configuration file
-   **Collector Endpoints**: Update OTEL collector and traceability API endpoints

## Development

### Build Scripts

-   `pnpm run build:core`: Build the main extension files (background, popup)
-   `pnpm run build:content`: Build the content script separately
-   `pnpm run build`: Build both core and content script files

### Project Dependencies

**Development Dependencies:**

-   `typescript`: TypeScript language support
-   `vite`: Build tool and bundler
-   `@types/firefox-webext-browser`: TypeScript definitions for Firefox WebExtension APIs
-   `@types/node`: Node.js type definitions
-   `concurrently`: Run multiple commands concurrently

### Extension Permissions

The extension requires the following Firefox permissions:

-   `geckoProfiler`: Access to Firefox's internal profiler
-   `storage`: Local storage for user preferences
-   `tabs`: Access to browser tabs for communication

### API Integration

The extension integrates with two main APIs:

1. **OpenTelemetry Collector** (`/v1/traces`): Receives energy trace data
2. **Traceability System**: Provides detailed energy consumption analysis
    - Coarse-grained endpoint: `/coarse-grained/{traceId}`
    - Fine-grained endpoint: `/fine-grained/{traceId}`

## Troubleshooting

### Common Issues

1. **Extension not loading**: Ensure the extension ID is added to Firefox's accepted profiler extensions list
2. **No power metrics**: Check platform compatibility (works best on Apple Silicon Macs)
3. **API connection errors**: Verify OTEL collector and traceability system are running
4. **Build failures**: Ensure Node.js >= 20 and all dependencies are installed

### Debug Information

-   Check browser console for extension logs
-   Monitor network requests to verify API communication
-   Use Firefox's `about:debugging` page to inspect extension state

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly with different platforms
5. Submit a pull request

## License

This project is developed by Berger-Levrault for internal energy monitoring and analysis purposes.
