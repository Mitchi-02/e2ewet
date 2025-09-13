import {
    GET_STATUS_ACTION,
    START_ACTION,
    STOP_ACTION,
    RESPONSE_READY_ACTION,
    OPEN_RESULTS_WINDOW_ACTION,
} from "./lib/constant";
import {
    ProfilerResponse,
    ProfilerState,
    TraceabilityResponse,
} from "./lib/types";
import {
    showTemporaryMessage,
    removeMessage,
    createToggleButton,
    updateButtonState,
    createTraceabilitySystemStyles,
} from "./lib/render";
import { getUserId } from "./lib/helpers";

let state: ProfilerState = "LOADING";
let pendingResults: TraceabilityResponse | null = null;
let currentButton: HTMLButtonElement | null = null;

const startProfilerAction = async (data: {
    userId: string | null;
}): Promise<void> => {
    try {
        await browser.runtime.sendMessage({
            action: START_ACTION,
            userId: data.userId,
        });
    } catch (error) {
        console.error("Error starting profiler:", error);
    }
};

const stopProfilerAction = async (): Promise<void> => {
    try {
        if (!currentButton) return;

        state = "LOADING";

        pendingResults = null;
        updateButtonState(currentButton, state);

        const response: ProfilerResponse = await browser.runtime.sendMessage({
            action: STOP_ACTION,
        });

        console.log("Profiler stop response:", response);

        if (!response?.success) {
            console.error("Failed to stop profiler:", response?.error);
            showErrorState("Failed to stop profiler");
        }
    } catch (error) {
        console.error("Error stopping profiler:", error);
        showErrorState("Error stopping profiler");
    }
};

const showErrorState = (message: string): void => {
    state = "IDLE";
    pendingResults = null;
    if (currentButton) {
        updateButtonState(currentButton, state);
        showTemporaryMessage(message, "error");
    }
};

const showResultsReady = (data: TraceabilityResponse): void => {
    state = "RESULTS_READY";
    pendingResults = data;
    if (currentButton) {
        updateButtonState(currentButton, state);
        showTemporaryMessage("Results ready - Click to view", "success", true);
    }
};

const getProfilerStatus = async (): Promise<{
    state: ProfilerState;
    pendingResults: TraceabilityResponse | null;
}> => {
    try {
        const response = await browser.runtime.sendMessage({
            action: GET_STATUS_ACTION,
        });
        console.log("Profiler status response:", response);
        return response.data;
    } catch (error) {
        console.error("Failed to get profiler status:", error);
        return {
            state: "IDLE",
            pendingResults: null,
        };
    }
};

const handleButtonClick = (button: HTMLButtonElement): void => {
    if (state === "LOADING") {
        return;
    }

    if (pendingResults) {
        browser.runtime
            .sendMessage({
                action: OPEN_RESULTS_WINDOW_ACTION,
            })
            .then((_) => {
                pendingResults = null;
                state = "IDLE";
                removeMessage();
                updateButtonState(button, state);
            })
            .catch((error) => {
                console.error("Error opening results window:", error);
                pendingResults = null;
                state = "IDLE";
                removeMessage();
                updateButtonState(button, state);
            });
        return;
    }

    if (state === "RUNNING") {
        state = "LOADING";
        stopProfilerAction();
        updateButtonState(button, state);
    } else {
        state = "RUNNING";
        startProfilerAction({ userId: getUserId() });
        updateButtonState(button, state);
    }
};

const initializeToggleButton = async (): Promise<void> => {
    // Inject styles once at startup
    createTraceabilitySystemStyles();

    const response = await getProfilerStatus();
    state = response.state;
    pendingResults = response.pendingResults;

    currentButton = createToggleButton(state, handleButtonClick);

    if (pendingResults) {
        showTemporaryMessage("Results ready - Click to view", "success", true);
    }
};

if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", initializeToggleButton);
} else {
    initializeToggleButton();
}

browser.runtime.onMessage.addListener((message: any) => {
    console.log("content received runtime message: ", message);
    if (message.action === RESPONSE_READY_ACTION) {
        state = "IDLE";
        if (message.data) {
            showResultsReady(message.data);
        } else {
            showErrorState("Processing failed");
        }
    }
});
