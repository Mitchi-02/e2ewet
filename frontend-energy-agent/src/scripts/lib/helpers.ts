import {
    DEFAULT_FEATURES,
    DEFAULT_USER_EVENTS,
    iconPaths,
    PING_ACTION,
    PROFILER_OPTIONS,
} from "./constant";
import { ProfilerState } from "./types";

export const getProfilerOptions = (): browser.geckoProfiler._StartSettings => {
    return {
        ...PROFILER_OPTIONS,
        features: DEFAULT_FEATURES,
    };
};

export const updateIcon = (targetIconState: ProfilerState): void => {
    const paths =
        iconPaths[targetIconState as keyof typeof iconPaths] || iconPaths.IDLE;
    if (browser.action && typeof browser.action.setIcon === "function") {
        browser.action
            .setIcon({ path: paths })
            .catch((e) => console.warn("Popup failed to set icon:", e));
    } else {
        console.warn("browser.action.setIcon API not available.");
    }
};

export const saveUserEvents = (
    userEventsCheckboxes: NodeListOf<HTMLInputElement>
): void => {
    const selectedUserEvents = Array.from(userEventsCheckboxes)
        .filter((checkbox) => checkbox.checked)
        .map((checkbox) => checkbox.value);

    browser.storage.local.set({ userEvents: selectedUserEvents });
};

const getUserEvents = async () => {
    try {
        const result = await browser.storage.local.get("userEvents");
        if (
            result.userEvents &&
            Array.isArray(result.userEvents) &&
            result.userEvents.length > 0
        ) {
            return result.userEvents;
        }
        return DEFAULT_USER_EVENTS;
    } catch (error) {
        console.error("Error loading user events from storage:", error);
        return DEFAULT_USER_EVENTS;
    }
};

export const getTraceabilityConfig = async () => {
    const userEvents = await getUserEvents();
    return {
        userEvents,
    };
};

export const getUserId = (): string => {
    return localStorage.getItem("userId") || "admin@petstore.com";
};

export const awaitTimeout = (ms: number): Promise<void> => {
    return new Promise((resolve) => setTimeout(resolve, ms));
};

export const formatEnergy = (value: number): string => {
    if (value >= 1000000) {
        return `${(value / 1000000).toFixed(4)} GWh`;
    }
    if (value >= 1000) {
        return `${(value / 1000).toFixed(4)} MWh`;
    }
    if (value >= 1) {
        return `${value.toFixed(4)} kWh`;
    }
    if (value >= 0.001) {
        return `${(value * 1000).toFixed(4)} Wh`;
    }
    if (value >= 0.000001) {
        return `${(value * 1000000).toFixed(4)} mWh`;
    }
    if (value >= 0.000000001) {
        return `${(value * 1000000000).toFixed(4)} μWh`;
    }
    if (value > 0) {
        return `${(value * 1000000000000).toFixed(4)} nWh`;
    }
    return "0 Wh";
};

export const pingFrontend = (): void => {
    browser.tabs.query({ active: true, currentWindow: true }).then((tabs) => {
        if (tabs[0]?.id) {
            browser.tabs.sendMessage(tabs[0].id, {
                action: PING_ACTION,
                data: null,
            });
        }
    });
};
