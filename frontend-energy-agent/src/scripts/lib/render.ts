import {
    CoarseResponse,
    FineResponse,
    TraceabilityResponse,
    UserEvent,
    HttpRequest,
    DatabaseQuery,
    ProfilerState,
} from "./types";
import {
    resultsStyles,
    contentStyles,
    PlayIcon,
    PauseIcon,
    SpinnerIcon,
    CheckIcon,
} from "./constant";
import { formatEnergy } from "./helpers";

export const createTraceabilitySystemStyles = (): void => {
    if (document.getElementById("energy-profiler-content-styles")) return;

    const style = document.createElement("style");
    style.id = "energy-profiler-content-styles";
    style.textContent = contentStyles;
    document.head.appendChild(style);
};

export const renderCoarseGrainedResults = (
    data: CoarseResponse,
    container: HTMLElement
): void => {
    const { total, frontend, backend, database } = data.energy;
    const { startTime, endTime } = data.duration;

    const start = new Date(startTime / 1000000);
    const end = new Date(endTime / 1000000);
    const durationMs = end.getTime() - start.getTime();
    const durationSeconds = (durationMs / 1000).toFixed(2);

    container.innerHTML = `
        <div class="energy-card duration">
            <div class="energy-label">Total Duration</div>
            <div class="energy-value">
                ${durationSeconds}
                <span class="energy-unit">seconds</span>
            </div>
            <div class="duration-details">
                ${start.toLocaleTimeString()} - ${end.toLocaleTimeString()}
            </div>
        </div>
        <div class="energy-card total">
            <div class="energy-label">Total Consumption</div>
            <div class="energy-value">
                ${formatEnergy(total)}
            </div>
        </div>
        <div class="coarse-energy-grid">
            <div class="energy-card frontend mini">
                <div class="energy-label">Frontend</div>
                <div class="energy-value-mini">
                    ${formatEnergy(frontend)}
                </div>
            </div>
            <div class="energy-card backend mini">
                <div class="energy-label">Backend</div>
                <div class="energy-value-mini">
                    ${formatEnergy(backend)}
                </div>
            </div>
            <div class="energy-card database mini">
                <div class="energy-label">Database</div>
                <div class="energy-value-mini">
                    ${formatEnergy(database)}
                </div>
            </div>
        </div>
    `;
};

export const renderFineGrainedResults = (
    data: FineResponse,
    container: HTMLElement
): void => {
    const { energy, duration, userEvents } = data;
    const start = new Date(duration.startTime / 1000000);
    const end = new Date(duration.endTime / 1000000);
    const durationMs = end.getTime() - start.getTime();
    const durationSeconds = (durationMs / 1000).toFixed(2);

    const summarySection = document.createElement("div");
    summarySection.className = "summary-section";
    summarySection.innerHTML = `
        <div class="energy-card duration">
            <div class="energy-label">Total Duration</div>
            <div class="energy-value">
                ${durationSeconds}
                <span class="energy-unit">seconds</span>
            </div>
            <div class="duration-details">
                ${start.toLocaleTimeString()} - ${end.toLocaleTimeString()}
            </div>
        </div>
        <div class="energy-grid">
            <div class="energy-card total mini">
                <div class="energy-label">Total</div>
                <div class="energy-value-mini">
                    ${formatEnergy(energy.total)}
                </div>
            </div>
            <div class="energy-card frontend mini">
                <div class="energy-label">Frontend</div>
                <div class="energy-value-mini">
                    ${formatEnergy(energy.frontend)}
                </div>
            </div>
            <div class="energy-card backend mini">
                <div class="energy-label">Backend</div>
                <div class="energy-value-mini">
                    ${formatEnergy(energy.backend)}
                </div>
            </div>
            <div class="energy-card database mini">
                <div class="energy-label">Database</div>
                <div class="energy-value-mini">
                    ${formatEnergy(energy.database)}
                </div>
            </div>
        </div>
    `;

    const userEventsSection = document.createElement("div");
    userEventsSection.className = "user-events-section";

    const sectionTitle = document.createElement("h3");
    sectionTitle.className = "section-title";
    sectionTitle.innerHTML = `
        User Interactions (${userEvents.length})
    `;

    const eventsContainer = document.createElement("div");
    eventsContainer.className = "events-container";

    userEvents.forEach((event: UserEvent, index: number) => {
        const eventItem = document.createElement("details");
        eventItem.className = "event-item";
        eventItem.setAttribute("data-index", index.toString());

        const eventHeader = document.createElement("summary");
        eventHeader.className = "event-header";
        eventHeader.innerHTML = `
            <div class="event-info">
                <span class="event-type">${event.eventType}</span>
                <span class="event-target">${event.target}</span>
                <span class="event-time">${new Date(
                    event.timestamp / 1000000
                ).toLocaleTimeString()}</span>
            </div>
            <div class="event-energy">
                <span class="energy-total">${formatEnergy(
                    event.energy.total
                )}</span>
                <span class="expand-icon"></span>
            </div>
        `;

        const eventDetails = document.createElement("div");
        eventDetails.className = "event-details-wrapper";

        const energyBreakdown = document.createElement("div");
        energyBreakdown.className = "event-energy-breakdown";
        energyBreakdown.innerHTML = `
            <div class="energy-breakdown-item frontend">
                <span class="label">Frontend</span>
                <span class="value">${formatEnergy(
                    event.energy.frontend
                )}</span>
            </div>
            <div class="energy-breakdown-item backend">
                <span class="label">Backend</span>
                <span class="value">${formatEnergy(event.energy.backend)}</span>
            </div>
            <div class="energy-breakdown-item database">
                <span class="label">Database</span>
                <span class="value">${formatEnergy(
                    event.energy.database
                )}</span>
            </div>
        `;
        eventDetails.appendChild(energyBreakdown);

        if (event.httpRequests && event.httpRequests.length > 0) {
            const httpRequestsSection = document.createElement("div");
            httpRequestsSection.className = "http-requests-section";

            const subsectionTitle = document.createElement("h4");
            subsectionTitle.className = "subsection-title";
            subsectionTitle.textContent = `HTTP Requests (${event.httpRequests.length})`;
            httpRequestsSection.appendChild(subsectionTitle);

            event.httpRequests.forEach((request: HttpRequest) => {
                const httpRequestItem = document.createElement("details");
                httpRequestItem.className = "http-request-item";

                const requestHeader = document.createElement("summary");
                requestHeader.className = "request-header";
                const startTime = new Date(request.startTime / 1000000);
                const endTime = new Date(request.endTime / 1000000);
                const duration = (
                    (endTime.getTime() - startTime.getTime()) /
                    1000
                ).toFixed(2);
                requestHeader.innerHTML = `
                    <div class="request-info">
                        <div class="request-line">
                            <span class="method">${request.method}</span>
                            <span class="url">${request.url}</span>
                        </div>
                        <div class="time-range-small">${startTime.toLocaleTimeString(
                            "en-US",
                            {
                                hour12: false,
                                hour: "2-digit",
                                minute: "2-digit",
                                second: "2-digit",
                                fractionalSecondDigits: 3,
                            } as any
                        )} - ${endTime.toLocaleTimeString("en-US", {
                    hour12: false,
                    hour: "2-digit",
                    minute: "2-digit",
                    second: "2-digit",
                    fractionalSecondDigits: 3,
                } as any)}</div>
                    </div>
                    <div class="request-duration">
                        <div class="duration-value">${duration}s</div>
                        <span class="expand-icon"></span>
                    </div>
                `;

                const requestDetails = document.createElement("div");
                requestDetails.className = "request-details-wrapper";

                let requestDetailsHTML = `
                    <div class="backend-info">
                        <div class="route-info">
                            <strong>Route</strong> ${request.backend.route}
                        </div>
                        <div class="backend-energy">
                            <div class="energy-breakdown-item total">
                                <span class="label">Total Energy</span>
                                <span class="value">${formatEnergy(
                                    request.backend.energy.total
                                )}</span>
                            </div>
                            <div class="energy-breakdown-item backend">
                                <span class="label">Backend Energy</span>
                                <span class="value">${formatEnergy(
                                    request.backend.energy.backend
                                )}</span>
                            </div>
                            <div class="energy-breakdown-item database">
                                <span class="label">Database Energy</span>
                                <span class="value">${formatEnergy(
                                    request.backend.energy.database
                                )}</span>
                            </div>
                        </div>
                `;

                if (
                    request.backend.databaseQueries &&
                    request.backend.databaseQueries.length > 0
                ) {
                    requestDetailsHTML += `
                        <div class="database-queries-section">
                            <h5 class="queries-title">Database Queries (${
                                request.backend.databaseQueries.length
                            })</h5>
                            ${request.backend.databaseQueries
                                .map(
                                    (query: DatabaseQuery) => `
                                <div class="query-item">
                                    <div class="query-statement">${
                                        query.statement
                                    }</div>
                                    <div class="query-energy">${formatEnergy(
                                        query.energy
                                    )}</div>
                                </div>
                            `
                                )
                                .join("")}
                        </div>
                    `;
                }

                requestDetailsHTML += "</div>";
                requestDetails.innerHTML = requestDetailsHTML;

                httpRequestItem.appendChild(requestHeader);
                httpRequestItem.appendChild(requestDetails);
                httpRequestsSection.appendChild(httpRequestItem);
            });

            eventDetails.appendChild(httpRequestsSection);
        }

        eventItem.appendChild(eventHeader);
        eventItem.appendChild(eventDetails);
        eventsContainer.appendChild(eventItem);
    });

    userEventsSection.appendChild(sectionTitle);
    userEventsSection.appendChild(eventsContainer);

    container.innerHTML = "";
    container.appendChild(summarySection);
    container.appendChild(userEventsSection);
};

export const generateResultsHTML = (response: TraceabilityResponse): string => {
    // Create a temporary container to render the results
    const tempContainer = document.createElement("div");

    // Render the results into the temporary container
    if (response.type === "coarse-grained") {
        renderCoarseGrainedResults(response, tempContainer);
    } else {
        renderFineGrainedResults(response, tempContainer);
    }

    // Get the rendered HTML content
    const resultsHTML = tempContainer.innerHTML;

    // Create complete HTML document as a string
    return `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>⚡ Energy Consumption Results</title>
    <style>
        ${resultsStyles}
    </style>
</head>
<body>
    <div class="energy-results">
        <h1 class="results-title">⚡ Energy Consumption Results</h1>
        ${resultsHTML}
    </div>
</body>
</html>`;
};

export const showTemporaryMessage = (
    message: string,
    type: "error" | "success",
    persistent: boolean = false
): void => {
    const existingMessage = document.getElementById("profiler-message");
    if (existingMessage) {
        existingMessage.remove();
    }

    const messageDiv = document.createElement("div");
    messageDiv.id = "profiler-message";
    messageDiv.className = type;
    messageDiv.textContent = message;

    document.body.appendChild(messageDiv);

    if (!persistent) {
        setTimeout(() => {
            messageDiv.remove();
        }, 3000);
    }
};

export const removeMessage = (): void => {
    const existingMessage = document.getElementById("profiler-message");
    if (existingMessage) {
        existingMessage.remove();
    }
};

export interface ButtonState {
    state: ProfilerState;
    pendingResults: TraceabilityResponse | null;
}

export const updateButtonState = (
    button: HTMLButtonElement,
    state: ProfilerState
): void => {
    if (state === "RESULTS_READY") {
        button.innerHTML = CheckIcon;
        button.style.cursor = "pointer";
        button.style.backgroundColor = "#28a745";
        button.disabled = false;
        return;
    }
    if (state === "LOADING") {
        button.innerHTML = SpinnerIcon;
        button.style.backgroundColor = "#ffc107";
        button.style.cursor = "not-allowed";
        button.disabled = true;
        return;
    }
    if (state === "RUNNING") {
        button.innerHTML = PauseIcon;
        button.style.backgroundColor = "#dc3545";
        button.style.cursor = "pointer";
        button.disabled = false;
        return;
    }

    button.innerHTML = PlayIcon;
    button.style.backgroundColor = "#28a745";
    button.style.cursor = "pointer";
    button.disabled = false;
};

export const createToggleButton = (
    state: ProfilerState,
    onButtonClick: (button: HTMLButtonElement) => void
): HTMLButtonElement => {
    const existingButton = document.getElementById("energy-profiler-toggle");
    if (existingButton) {
        return existingButton as HTMLButtonElement;
    }

    const button = document.createElement("button");
    button.id = "energy-profiler-toggle";
    button.style.position = "fixed";
    button.style.bottom = "20px";
    button.style.right = "20px";
    button.style.zIndex = "9999";
    button.style.width = "80px";
    button.style.height = "80px";
    button.style.backgroundColor = "#ffc107";
    button.style.color = "white";
    button.style.border = "none";
    button.style.borderRadius = "50%";
    button.style.cursor = "not-allowed";
    button.style.display = "flex";
    button.style.alignItems = "center";
    button.style.justifyContent = "center";
    button.style.boxShadow = "0 4px 12px rgba(0,0,0,0.15)";

    button.innerHTML = SpinnerIcon;
    button.disabled = true;

    button.addEventListener("click", () => {
        onButtonClick(button);
    });

    document.body.appendChild(button);

    updateButtonState(button, state);

    return button;
};
