import {
    GET_STATUS_ACTION,
    START_ACTION,
    STOP_ACTION,
    RESPONSE_READY_ACTION,
    OPEN_RESULTS_WINDOW_ACTION,
} from "./lib/constant";
import { handleProfilerData } from "./lib/data-handler";
import {
    getProfilerOptions,
    getTraceabilityConfig,
    pingFrontend,
    updateIcon,
} from "./lib/helpers";
import { generateResultsHTML } from "./lib/render";
import {
    ProfilerMessage,
    ProfilerState,
    SendResponseFunction,
    TraceabilityResponse,
    UserId,
} from "./lib/types";

var state: ProfilerState = "IDLE";
let pendingResults: TraceabilityResponse | null;

let userId: UserId | null = null;

let intervalId: number | null = null;

const startProfiler = (
    sendResponse?: SendResponseFunction,
    message?: ProfilerMessage
): boolean => {
    pendingResults = null;
    updateIcon("LOADING");
    if (state !== "IDLE") {
        console.warn("Profiler already running.");
        if (sendResponse) {
            sendResponse({
                success: false,
                error: "Profiler already running.",
            });
        }
        return true;
    }
    const profilerOptions = getProfilerOptions();

    console.log("Starting profiler with options:", profilerOptions);
    browser.geckoProfiler
        .start(profilerOptions)
        .then(() => {
            if (message?.userId) {
                userId = message.userId;
            }
            console.log("Profiler started successfully.");
            state = "RUNNING";
            updateIcon("RUNNING");
            if (sendResponse) {
                sendResponse({ success: true });
            }
        })
        .catch((error: Error) => {
            console.error("Error starting profiler:", error);
            state = "IDLE";
            if (sendResponse) {
                sendResponse({
                    success: false,
                    error: error?.message || "Unknown error",
                });
            }
        });
    intervalId = setInterval(() => {
        pingFrontend();
    }, 5000);
    return true;
};

const stopProfiler = (sendResponse?: SendResponseFunction): boolean => {
    if (state !== "RUNNING") {
        console.warn("Profiler is not running.");
        if (sendResponse) {
            sendResponse({ success: false, error: "Profiler not running." });
        }
        return true;
    }

    state = "LOADING";
    updateIcon("LOADING");

    if (sendResponse) {
        sendResponse({ success: true });
    }

    processProfilerData();

    return true;
};

const processProfilerData = async (): Promise<void> => {
    try {
        console.log("Profiler paused successfully. Collecting data...");
        const data = await browser.geckoProfiler
            .pause()
            .then(() => browser.geckoProfiler.getProfile());
        await browser.geckoProfiler.stop();

        const config = await getTraceabilityConfig();
        const traceabilityResponse = await handleProfilerData(
            data,
            config.userEvents,
            userId
        );

        state = "RESULTS_READY";
        updateIcon("RESULTS_READY");
        pendingResults = traceabilityResponse;
        browser.tabs
            .query({ active: true, currentWindow: true })
            .then((tabs) => {
                if (tabs[0]?.id) {
                    browser.tabs.sendMessage(tabs[0].id, {
                        action: RESPONSE_READY_ACTION,
                        data: traceabilityResponse,
                    });
                }
            });
    } catch (error) {
        console.error("Error processing profiler data:", error);
        state = "IDLE";
        updateIcon("IDLE");
        pendingResults = null;
        browser.tabs
            .query({ active: true, currentWindow: true })
            .then((tabs) => {
                if (tabs[0]?.id) {
                    browser.tabs.sendMessage(tabs[0].id, {
                        action: RESPONSE_READY_ACTION,
                        data: null,
                    });
                }
            });
        if (intervalId) {
            clearInterval(intervalId);
            intervalId = null;
        }
    }
};

const getStatus = (sendResponse?: SendResponseFunction): boolean => {
    updateIcon(state);
    if (sendResponse) {
        sendResponse({
            success: true,
            data: {
                state: state,
                pendingResults: pendingResults,
            },
        });
    }
    return true;
};

const openResultsWindow = (sendResponse?: SendResponseFunction): boolean => {
    if (!pendingResults) {
        if (sendResponse) {
            sendResponse({
                success: false,
                error: "No results available",
            });
        }
        if (intervalId) {
            clearInterval(intervalId);
            intervalId = null;
        }
        return true;
    }

    const htmlContent = generateResultsHTML(pendingResults);

    const blob = new Blob([htmlContent], { type: "text/html" });
    const blobUrl = URL.createObjectURL(blob);

    browser.tabs
        .create({
            url: blobUrl,
            active: true,
        })
        .then((_) => {
            setTimeout(() => {
                URL.revokeObjectURL(blobUrl);
            }, 2000);

            state = "IDLE";
            updateIcon("IDLE");
            pendingResults = null;

            if (sendResponse) {
                sendResponse({ success: true });
            }
        })
        .catch((error) => {
            console.error("Error opening results window:", error);
            URL.revokeObjectURL(blobUrl);
            if (sendResponse) {
                sendResponse({
                    success: false,
                    error: "Failed to open results window",
                });
            }
        });

    if (intervalId) {
        clearInterval(intervalId);
        intervalId = null;
    }

    return true;
};

const HANDLER: {
    [key: string]: (
        sendResponse?: SendResponseFunction,
        message?: ProfilerMessage
    ) => boolean;
} = {
    [GET_STATUS_ACTION]: getStatus,
    [START_ACTION]: startProfiler,
    [STOP_ACTION]: stopProfiler,
    [OPEN_RESULTS_WINDOW_ACTION]: openResultsWindow,
};

browser.runtime.onMessage.addListener(
    (message: ProfilerMessage, _: any, sendResponse: SendResponseFunction) => {
        console.log("Background received runtime message:", message.action);
        if (HANDLER[message.action]) {
            return HANDLER[message.action](sendResponse, message);
        }
        return false;
    }
);
