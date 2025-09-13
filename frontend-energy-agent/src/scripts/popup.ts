import { GET_STATUS_ACTION } from "./lib/constant";
import { getTraceabilityConfig, saveUserEvents } from "./lib/helpers";
import { ProfilerResponse, ProfilerState } from "./lib/types";

const statusArea = document.querySelector(".status-area") as HTMLDivElement;
const statusText = document.getElementById("statusText") as HTMLSpanElement;
const statusIcon = document.getElementById("statusIcon") as HTMLSpanElement;
const spinner = document.getElementById("spinner") as HTMLSpanElement;
const userEventsCheckboxes = document.querySelectorAll<HTMLInputElement>(
    'input[name="userEvents"]'
);

const updateUI = (state: ProfilerState, message = ""): void => {
    statusArea.classList.remove(
        "status-idle",
        "status-running",
        "status-loading"
    );
    spinner.classList.add("hidden");
    statusIcon.textContent = "";

    switch (state) {
        case "RUNNING":
            statusArea.classList.add("status-running");
            statusText.textContent = message || "Profiling is active.";
            statusIcon.textContent = "🟢";
            break;
        case "LOADING":
            statusArea.classList.add("status-loading");
            statusText.textContent = message || "Processing...";
            spinner.classList.remove("hidden");
            statusIcon.textContent = "⏳";
            break;
        default:
            statusArea.classList.add("status-idle");
            statusText.textContent = message || "Ready to profile.";
            statusIcon.textContent = "⚪";
            break;
    }
};

const initializePopup = async (): Promise<void> => {
    updateUI("IDLE", "Checking status...");
    try {
        const config = await getTraceabilityConfig();
        userEventsCheckboxes.forEach((checkbox) => {
            checkbox.checked = config.userEvents.includes(
                checkbox.value as any
            );
            checkbox.addEventListener("change", () => {
                saveUserEvents(userEventsCheckboxes);
            });
        });
        const response: ProfilerResponse = await browser.runtime.sendMessage({
            action: GET_STATUS_ACTION,
        });
        updateUI(response.data?.state as ProfilerState);
    } catch (error: any) {
        console.error("Error getting initial status:", error);
        updateUI("IDLE");
    }
};

document.addEventListener("DOMContentLoaded", initializePopup);
