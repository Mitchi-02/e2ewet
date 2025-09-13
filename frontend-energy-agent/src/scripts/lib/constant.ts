export const GET_STATUS_ACTION = "GET_PROFILER_STATUS";
export const START_ACTION = "START_PROFILER";
export const STOP_ACTION = "STOP_PROFILER";

export const RESPONSE_READY_ACTION = "RESPONSE_READY";
export const OPEN_RESULTS_WINDOW_ACTION = "OPEN_RESULTS_WINDOW";

export const PING_ACTION = "PING";

export const DEFAULT_FEATURES: browser.geckoProfiler.ProfilerFeature[] = [
    "power",
    "nostacksampling",
];

export const DEFAULT_USER_EVENTS: string[] = [];

export const PROFILER_OPTIONS = {
    bufferSize: 1073741824, // 1 GiB (1024^3 bytes)
    interval: 20, // 20 ms sampling interval
    threads: ["GeckoMain"],
};

export const iconPaths = {
    IDLE: {
        48: "icons/icon-idle-48.png",
    },
    RUNNING: {
        48: "icons/icon-running-48.png",
    },
    LOADING: {
        48: "icons/icon-loading-48.png",
    },
    RESULTS_READY: {
        48: "icons/icon-idle-48.png",
    },
};

export const ENERGY_UNIT = "pWh";

export const PlayIcon = `<svg width="32" height="32" viewBox="0 0 24 24" fill="currentColor">
    <path d="M8 5v14l11-7z"/>
</svg>`;

export const PauseIcon = `<svg width="32" height="32" viewBox="0 0 24 24" fill="currentColor">
    <path d="M6 19h4V5H6v14zm8-14v14h4V5h-4z"/>
</svg>`;

export const SpinnerIcon = `<svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" class="animate-spin">
    <circle cx="12" cy="12" r="9" opacity="0.25"/>
    <path d="M12 3a9 9 0 0 1 9 9"/>
</svg>`;

export const CheckIcon = `<svg width="28" height="28" viewBox="0 0 24 24" fill="currentColor">
    <path d="M9 16.17L4.83 12l-1.42 1.41L9 19 21 7l-1.41-1.41z"/>
</svg>`;

export const contentStyles = `
        /* Temporary message styles for content script */
        #profiler-message {
            position: fixed;
            bottom: 110px;
            right: 20px;
            color: white;
            padding: 8px 12px;
            border-radius: 4px;
            font-size: 12px;
            z-index: 9998;
            max-width: 200px;
            text-align: center;
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
        }
        
        #profiler-message.error {
            background-color: #dc3545;
        }
        
        #profiler-message.success {
            background-color: #28a745;
        }

        /* Spinner animation for buttons */
        .animate-spin {
            animation: spin 1s linear infinite;
        }

        @keyframes spin {
            0% { transform: rotate(0deg); }
            100% { transform: rotate(360deg); }
        }
    `;

export const resultsStyles = `
        .energy-modal-overlay {
            position: fixed;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            background: rgba(0, 0, 0, 0.7);
            z-index: 10000;
            display: flex;
            align-items: center;
            justify-content: center;
            animation: fadeIn 0.3s ease;
        }
        
        .energy-modal {
            background: white;
            border-radius: 12px;
            padding: 1.5rem 32px;
            max-width: 900px;
            width: 90%;
            box-shadow: 0 20px 60px rgba(0, 0, 0, 0.3);
            animation: slideIn 0.3s ease;
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
        }
        
        .energy-modal-header {
            display: flex;
            justify-content: space-between;
            align-items: center;
            margin-bottom: 24px;
            padding-bottom: 16px;
            border-bottom: 1px solid #e0e0e0;
        }
        
        .energy-modal-title {
            font-size: 24px;
            font-weight: 600;
            color: #2c3e50;
            margin: 0;
            display: flex;
            align-items: center;
            gap: 12px;
        }
        
        .energy-modal-close {
            cursor: pointer;
            background: none;
            aspect-ratio: 1 / 1;
            width: 32px;
            height: 32px;
            display: flex;
            align-items: center;
            justify-content: center;
            border: none;
            font-size: 24px;
            color: #666;
            border-radius: 50%;
            transition: background-color 0.2s;
        }
        
        .energy-modal-close:hover {
            background-color: #f0f0f0;
        }
        
        .energy-results {
            display: grid;
            gap: 16px;
            width: 100%;
            max-width: 900px;
            background: white;
            padding: 32px 20px;
            border-radius: 8px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }
        
        .energy-card {
            background: #f8f9fa;
            border-radius: 8px;
            padding: 20px;
            border-left: 4px solid #4CAF50;
            transition: transform 0.2s;
        }
        
        .energy-card:hover {
            transform: translateY(-2px);
        }
        
        .energy-card.total {
            border-left-color: #2196F3;
            background: linear-gradient(135deg, #e3f2fd 0%, #f8f9fa 100%);
        }
        
        .energy-card.frontend {
            border-left-color: #FF9800;
        }
        
        .energy-card.backend {
            border-left-color: #9C27B0;
        }
        
        .energy-card.database {
            border-left-color: #F44336;
        }
        
        .energy-label {
            font-size: 14px;
            color: #666;
            margin-bottom: 8px;
            font-weight: 500;
            text-transform: uppercase;
            letter-spacing: 0.5px;
        }
        
        .energy-value {
            font-size: 28px;
            font-weight: 700;
            color: #2c3e50;
            display: flex;
            align-items: baseline;
            gap: 6px;
        }
        
        .energy-unit {
            font-size: 16px;
            color: #666;
            font-weight: 400;
        }
        
        /* Error modal styles */
        .error-modal {
            max-width: 500px;
        }
        
        .error-content {
            display: flex;
            flex-direction: column;
            align-items: center;
            text-align: center;
            padding: 20px;
        }
        
        .error-icon {
            font-size: 48px;
            margin-bottom: 16px;
        }
        
        .error-message h3 {
            color: #2c3e50;
            margin: 0 0 12px 0;
            font-size: 20px;
            font-weight: 600;
        }
        
        .error-message p {
            color: #666;
            margin: 0;
            font-size: 16px;
            line-height: 1.5;
        }
        
        .energy-card.duration {
            border-left-color: #607D8B;
            background: linear-gradient(135deg, #eceff1 0%, #f8f9fa 100%);
        }
        
        .duration-details {
            margin-top: 8px;
            color: #666;
            font-weight: 500;
            font-size: 1rem;
        }
        
        .summary-section {
            margin-bottom: 24px;
            padding-bottom: 16px;
            border-bottom: 1px solid #e0e0e0;
        }
        
        .energy-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
            gap: 12px;
            margin-top: 16px;
        }
        
        .coarse-energy-grid {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 16px;
        }
        
        .energy-card.mini {
            padding: 12px;
            border-left-width: 3px;
        }
        
        .energy-value-mini {
            font-size: 18px;
            font-weight: 600;
            color: #2c3e50;
            display: flex;
            align-items: baseline;
            gap: 4px;
        }
        
        .energy-unit-mini {
            font-size: 12px;
            color: #666;
            font-weight: 400;
        }
        
        .section-title {
            font-size: 18px;
            font-weight: 600;
            color: #2c3e50;
            margin: 0 0 16px 0;
            display: flex;
            align-items: center;
            gap: 8px;
        }
        
        .subsection-title {
            font-size: 14px;
            font-weight: 600;
            color: #546e7a;
            margin: 12px 0 8px 0;
        }
        
        .queries-title {
            font-size: 12px;
            font-weight: 600;
            color: #78909c;
            margin: 8px 0 6px 0;
        }
        
        .expand-icon {
            font-size: 14px;
            transition: transform 0.2s;
            color: #666;
        }
        
        .event-item {
            border: 1px solid #e0e0e0;
            border-radius: 8px;
            margin-bottom: 12px;
            overflow: hidden;
        }
        
        .event-header {
            padding: 16px;
            background: #f8f9fa;
            cursor: pointer;
            display: flex;
            justify-content: space-between;
            align-items: center;
            transition: background-color 0.2s;
        }
        
        .event-header:hover {
            background: #f0f2f3;
        }
        
        .event-info {
            display: flex;
            align-items: center;
            gap: 12px;
            flex: 1;
        }
        
        .event-type {
            background: #4CAF50;
            color: white;
            padding: 4px 8px;
            border-radius: 4px;
            font-size: 12px;
            font-weight: 600;
            text-transform: uppercase;
        }
        
        .event-target {
            font-family: monospace;
            background: #f0f0f0;
            padding: 2px 6px;
            border-radius: 3px;
            font-size: 12px;
            color: #666;
        }
        
        .event-time {
            font-size: 12px;
            color: #888;
        }
        
        .event-energy {
            display: flex;
            align-items: center;
            gap: 8px;
        }
        
        .energy-total {
            font-weight: 600;
            color: #2c3e50;
        }
        
        .event-details {
            padding: 16px;
            background: white;
            border-top: 1px solid #e0e0e0;
        }
        
        .event-energy-breakdown {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(140px, 1fr));
            gap: 12px;
            margin-bottom: 16px;
        }
        
        .energy-breakdown-item {
            display: flex;
            justify-content: space-between;
            align-items: center;
            padding: 8px 12px;
            background: #f8f9fa;
            border-radius: 6px;
            border-left: 3px solid #4CAF50;
        }
        
        .energy-breakdown-item.frontend {
            border-left-color: #FF9800;
        }
        
        .energy-breakdown-item.backend {
            border-left-color: #9C27B0;
        }
        
        .energy-breakdown-item.database {
            border-left-color: #F44336;
        }
        
        .energy-breakdown-item .label {
            font-size: 12px;
            color: #666;
            font-weight: 500;
        }
        
        .energy-breakdown-item .value {
            font-size: 14px;
            font-weight: 600;
            color: #2c3e50;
        }
        
        .http-requests-section {
            margin-top: 16px;
        }
        
        .http-request-item {
            border: 1px solid #e8eaf6;
            border-radius: 6px;
            margin-bottom: 8px;
            overflow: hidden;
        }
        
        .request-header {
            padding: 12px;
            background: #fafafa;
            cursor: pointer;
            display: flex;
            justify-content: space-between;
            align-items: flex-start;
            transition: background-color 0.2s;
        }
        
        .request-header:hover {
            background: #f0f0f0;
        }
        
        .request-info {
            display: flex;
            flex-direction: column;
            gap: 4px;
            flex: 1;
        }
        
        .request-line {
            display: flex;
            align-items: center;
            gap: 8px;
        }
        
        .method {
            padding: 2px 6px;
            border-radius: 3px;
            font-size: 11px;
            font-weight: 600;
            color: white;
            background: #2196F3;
        }
        
        .url {
            font-family: monospace;
            font-size: 12px;
            color: #666;
        }
        
        .request-duration {
            font-size: 12px;
            color: #666;
            display: flex;
            align-items: center;
            gap: 4px;
        }
        
        .duration-value {
            font-weight: 600;
            color: #2c3e50;
        }
        
        .time-range-small {
            margin-top: 4px;
            font-size: 12px;
            font-weight: 500;
            color: #888;
        }
        
        .request-details {
            padding: 12px;
            background: white;
            border-top: 1px solid #e8eaf6;
        }
        
        .route-info {
            margin-bottom: 12px;
            padding: 8px;
            background: #f3e5f5;
            border-radius: 4px;
            font-size: 12px;
        }
        
        .backend-energy {
            display: grid;
            grid-template-columns: 1fr 1fr 1fr;
            gap: 8px;
            margin-bottom: 12px;
        }
        
        .database-queries-section {
            margin-top: 12px;
            padding: 8px;
            background: #fafafa;
            border-radius: 4px;
        }
        
        .query-item {
            display: flex;
            justify-content: space-between;
            align-items: flex-start;
            padding: 6px 8px;
            margin-bottom: 4px;
            background: white;
            border-radius: 3px;
            border-left: 2px solid #F44336;
        }
        
        .query-statement {
            line-height: 1.4;
            font-family: monospace;
            font-size: 11px;
            color: #333;
            flex: 1;
            margin-right: 8px;
            word-break: break-word;
        }
        
        .query-energy {
            font-size: 11px;
            font-weight: 600;
            color: #333;
            white-space: nowrap;
        }
        
        /* Loading modal styles */
        .loading-content {
            display: flex;
            flex-direction: column;
            align-items: center;
            justify-content: center;
            padding: 40px;
            padding-top: 1.75rem;
            text-align: center;
        }
        
        .loading-spinner {
            width: 48px;
            height: 48px;
            border: 4px solid #f3f3f3;
            border-top: 4px solid #333;
            border-radius: 50%;
            animation: spin 1s linear infinite;
            margin-bottom: 20px;
        }
        
        .loading-text {
            font-size: 16px;
            color: #666;
            margin: 0;
            font-weight: 500;
        }
        
        @keyframes fadeIn {
            from { opacity: 0; }
            to { opacity: 1; }
        }
        
        @keyframes slideIn {
            from { transform: translateY(-20px) scale(0.95); opacity: 0; }
            to { transform: translateY(0) scale(1); opacity: 1; }
        }
        
        /* Results window specific styles */
        body {
            margin: 0;
            padding: 20px;
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            background: #f5f5f5;
            min-height: 100vh;
            display: flex;
            justify-content: center;
            align-items: center;
            box-sizing: border-box;
        }
        
        .results-title {
            margin: 0 0 24px 0;
            color: #333;
            font-size: 24px;
            font-weight: 600;
            text-align: center;
        }
        
        /* CSS-only expand/collapse using details/summary */
        .event-item {
            border: 1px solid #e0e0e0;
            border-radius: 8px;
            margin-bottom: 12px;
            overflow: hidden;
        }
        
        .event-details-wrapper {
            padding: 16px;
            background: white;
            border-top: 1px solid #e0e0e0;
        }
        
        .request-details-wrapper {
            padding: 12px;
            background: white;
            border-top: 1px solid #e8eaf6;
        }
        
        details > summary {
            list-style: none;
            cursor: pointer;
        }
        
        details > summary::-webkit-details-marker {
            display: none;
        }
        
        /* Update expand icon based on details state */
        details summary .expand-icon::before {
            content: "▶";
        }
        
        details[open] summary .expand-icon::before {
            content: "▼";
        }
        
        details summary .expand-icon {
            font-size: 14px;
            color: #666;
        }
    `;
