/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: web/dashboard.js
 *
 * Description: Polls the metrics API, renders backend cards and charts, and tracks observed health transitions in browser memory.
 * Operational requirements: Modern browser; serve web/ through the Go admin server; metrics endpoint /admin/stats.
 * Known limitations: History is browser-local and resets on reload; polling may miss short health transitions.
 */


// ==========================================
// GoBalancer - Monitoring Dashboard
// ==========================================

"use strict";

// same-origin metrics endpoint.
const API_URL = "/admin/stats";
// delay between completed polls in milliseconds.
const REFRESH_INTERVAL = 1000;
// maximum retained traffic samples.
const MAX_HISTORY = 60;
// maximum retained health transitions.
const MAX_EVENTS = 30;

// Dashboard state.
// assigned-request count from the previous valid sample.
let previousRequests = null;
// previous sample time in milliseconds.
let previousTimestamp = null;
// previous observed monitoring uptime.
let previousUptime = null;

// last observed health state by backend URL.
const backendHealth = new Map();

// bounded list of recent rate samples.
let trafficHistory = [];
// newest-first list of observed health transitions.
let healthEvents = [];

// ------------------------------------------
// Utility functions
// ------------------------------------------

/*
 * setText: Set the text of an existing DOM element.
 * Preconditions: Required dashboard elements exist.
 * Postconditions: Set the text of an existing DOM element.
 * Parameters:
 *     id (IN) - DOM element identifier.
 *     value (IN) - value to display or format.
 * Returns: None.
 */
function setText(id, value) {
    document.getElementById(id).textContent = value;
}

/*
 * formatNumber: Format a number with locale separators.
 * Preconditions: Inputs have the expected types.
 * Postconditions: Format a number with locale separators.
 * Parameters:
 *     value (IN) - value to display or format.
 * Returns: Localized string.
 */
function formatNumber(value) {
    return Number(value).toLocaleString();
}

/*
 * formatUptime: Convert elapsed seconds to hours, minutes and seconds.
 * Preconditions: Inputs have the expected types.
 * Postconditions: Convert elapsed seconds to hours, minutes and seconds.
 * Parameters:
 *     seconds (IN) - elapsed seconds.
 * Returns: Formatted duration string.
 */
function formatUptime(seconds) {
    seconds = Math.max(0, Math.floor(seconds));

    // whole elapsed hours.
    const hours = Math.floor(seconds / 3600);
    // remaining whole minutes.
    const minutes = Math.floor((seconds % 3600) / 60);
    // remaining seconds.
    const remaining = seconds % 60;

    return [hours, minutes, remaining]
        .map(value => String(value).padStart(2, "0"))
        .join(":");
}

/*
 * formatAlgorithm: Map an algorithm identifier to its display name.
 * Preconditions: Inputs have the expected types.
 * Postconditions: Map an algorithm identifier to its display name.
 * Parameters:
 *     algorithm (IN) - routing identifier.
 * Returns: Display name or original identifier.
 */
function formatAlgorithm(algorithm) {
    // mapping from algorithm identifiers to labels.
    const names = {
        "round-robin": "Round Robin",
        "weighted-round-robin": "Weighted Round Robin",
        "least-connections": "Least Connections"
    };

    return names[algorithm] || algorithm;
}

/*
 * formatTime: Convert a timestamp to local display time.
 * Preconditions: Inputs have the expected types.
 * Postconditions: Convert a timestamp to local display time.
 * Parameters:
 *     timestamp (IN) - sample time in milliseconds or timestamp string as applicable.
 * Returns: Localized time string.
 */
function formatTime(timestamp) {
    return new Date(timestamp).toLocaleTimeString();
}

/*
 * createElement: Create a DOM element with optional class and text.
 * Preconditions: Inputs have the expected types.
 * Postconditions: Create a DOM element with optional class and text.
 * Parameters:
 *     tag (IN) - HTML element name.
 *     className (IN) - optional CSS class.
 *     text (IN) - optional text content.
 * Returns: New DOM element.
 */
function createElement(tag, className, text) {
    // newly created DOM element.
    const element = document.createElement(tag);

    if (className) {
        element.className = className;
    }

    if (text !== undefined) {
        element.textContent = text;
    }

    return element;
}

/*
 * calculateShare: Calculate percentage of assigned requests, or zero for no traffic.
 * Preconditions: Inputs have the expected types.
 * Postconditions: Calculate percentage of assigned requests, or zero for no traffic.
 * Parameters:
 *     requests (IN) - assigned requests.
 *     total (IN) - aggregate requests.
 * Returns: Numeric percentage.
 */
function calculateShare(requests, total) {
    if (total <= 0) {
        return 0;
    }

    return (requests / total) * 100;
}

/*
 * showEmptyState: Replace a container with an empty-state message.
 * Preconditions: Required dashboard elements exist.
 * Postconditions: Replace a container with an empty-state message.
 * Parameters:
 *     container (IN/OUT) - DOM container to update.
 *     message (IN) - display message.
 * Returns: None.
 */
function showEmptyState(container, message) {
    container.replaceChildren(
        createElement("p", "empty-state", message)
    );
}

// ------------------------------------------
// Connection status
// ------------------------------------------

/*
 * setConnectionStatus: Update connection indicator classes and label.
 * Preconditions: Required dashboard elements exist.
 * Postconditions: Update connection indicator classes and label.
 * Parameters:
 *     online (IN) - API availability flag.
 * Returns: None.
 */
function setConnectionStatus(online) {
    // connection status DOM element.
    const status = document.getElementById(
        "connection-status"
    );

    status.classList.remove("online", "offline");

    if (online) {
        status.classList.add("online");
        setText("connection-text", "Live");
    } else {
        status.classList.add("offline");
        setText("connection-text", "Disconnected");
    }
}

// ------------------------------------------
// Requests per second
// ------------------------------------------

/*
 * calculateRequestRate: Compute assignment rate using successive observations and update baseline.
 * Preconditions: Inputs have the expected types.
 * Postconditions: Compute assignment rate using successive observations and update baseline.
 * Parameters:
 *     total (IN) - aggregate requests.
 *     timestamp (IN) - sample time in milliseconds or timestamp string as applicable.
 * Returns: Numeric rate or null if no valid prior sample.
 */
function calculateRequestRate(total, timestamp) {
    // calculated requests per second or null.
    let rate = null;

    if (
        previousRequests !== null &&
        previousTimestamp !== null
    ) {
        // time difference between valid samples in seconds.
        const elapsedSeconds =
            (timestamp - previousTimestamp) / 1000;

        // increase in assigned requests between samples.
        const requestDifference =
            total - previousRequests;

        if (
            elapsedSeconds > 0 &&
            requestDifference >= 0
        ) {
            rate = requestDifference / elapsedSeconds;
        }
    }

    previousRequests = total;
    previousTimestamp = timestamp;

    return rate;
}

// ------------------------------------------
// Global metrics
// ------------------------------------------

/*
 * updateOverview: Update aggregate metrics and backend availability colors.
 * Preconditions: Required dashboard elements exist.
 * Postconditions: Update aggregate metrics and backend availability colors.
 * Parameters:
 *     stats (IN) - metrics API response.
 *     rate (IN) - assignments per second or null.
 * Returns: None.
 */
function updateOverview(stats, rate) {
    setText(
        "total-requests",
        formatNumber(stats.total_requests)
    );

    setText(
        "healthy-backends",
        `${stats.healthy_backends} / ${stats.total_backends}`
    );

    setText(
        "active-requests",
        formatNumber(stats.active_requests)
    );

    setText(
        "failed-requests",
        formatNumber(stats.failed_requests)
    );

    setText(
        "requests-per-second",
        rate === null ? "--" : rate.toFixed(1)
    );

    setText(
        "uptime",
        formatUptime(stats.uptime_seconds)
    );

    setText(
        "algorithm",
        formatAlgorithm(stats.algorithm)
    );

    setText(
        "backend-count",
        `${stats.total_backends} servers`
    );

    setText(
        "last-updated",
        formatTime(stats.timestamp)
    );

    // health summary element.
    const healthyMetric = document.getElementById(
        "healthy-backends"
    );

    if (stats.healthy_backends === 0) {
        healthyMetric.style.color = "var(--danger)";
    } else if (
        stats.healthy_backends < stats.total_backends
    ) {
        healthyMetric.style.color = "var(--warning)";
    } else {
        healthyMetric.style.color = "var(--success)";
    }
}

// ------------------------------------------
// Individual backend cards
// ------------------------------------------

/*
 * createBackendStat: Build a labeled statistic element.
 * Preconditions: Inputs have the expected types.
 * Postconditions: Build a labeled statistic element.
 * Parameters:
 *     label (IN) - display label.
 *     value (IN) - value to display or format.
 * Returns: New statistic element.
 */
function createBackendStat(label, value) {
    // individual statistic container.
    const stat = createElement("div", "backend-stat");

    stat.append(
        createElement(
            "p",
            "backend-stat-label",
            label
        ),

        createElement(
            "p",
            "backend-stat-value",
            formatNumber(value)
        )
    );

    return stat;
}

/*
 * createBackendCard: Build a backend card with counters and traffic share.
 * Preconditions: Inputs have the expected types.
 * Postconditions: Build a backend card with counters and traffic share.
 * Parameters:
 *     backend (IN) - individual backend statistics.
 *     totalRequests (IN) - aggregate assigned requests.
 * Returns: New backend article element.
 */
function createBackendCard(backend, totalRequests) {
    // CSS class representing backend availability.
    const healthClass = backend.healthy
        ? "healthy"
        : "unhealthy";

    // backend article element.
    const card = createElement(
        "article",
        `backend-card ${healthClass}`
    );

    // Backend name and address.
    // backend identity and health header.
    const header = createElement(
        "div",
        "backend-header"
    );

    // backend identity container.
    const identity = createElement("div");

    identity.append(
        createElement(
            "h3",
            "backend-name",
            backend.name
        ),

        createElement(
            "p",
            "backend-url",
            backend.url
        )
    );

    // health label element.
    const badge = createElement(
        "span",
        `health-badge ${healthClass}`,
        backend.healthy ? "Healthy" : "Offline"
    );

    header.append(identity, badge);

    // Backend statistics.
    // statistic container or decoded API payload.
    const stats = createElement(
        "div",
        "backend-stats"
    );

    stats.append(
        createBackendStat(
            "Assigned Requests",
            backend.total_requests
        ),

        createBackendStat(
            "Active Requests",
            backend.active_requests
        ),

        createBackendStat(
            "Proxy Failures",
            backend.failed_requests
        ),

        createBackendStat(
            "Weight",
            backend.weight
        )
    );

    // Traffic share.
    // percentage of assigned requests.
    const share = calculateShare(
        backend.total_requests,
        totalRequests
    );

    // label and value above the share bar.
    const trafficLabel = createElement(
        "div",
        "traffic-label"
    );

    trafficLabel.append(
        createElement(
            "span",
            null,
            "Traffic Share"
        ),

        createElement(
            "span",
            null,
            `${share.toFixed(1)}%`
        )
    );

    // traffic share track.
    const progressBar = createElement(
        "div",
        "progress-bar"
    );

    // colored portion of the traffic share bar.
    const progressFill = createElement(
        "div",
        "progress-fill"
    );

    progressFill.style.width = `${share}%`;

    progressBar.appendChild(progressFill);

    card.append(
        header,
        stats,
        trafficLabel,
        progressBar
    );

    return card;
}

/*
 * updateBackendCards: Replace backend card contents from metrics.
 * Preconditions: Required dashboard elements exist.
 * Postconditions: Replace backend card contents from metrics.
 * Parameters:
 *     stats (IN) - metrics API response.
 * Returns: None.
 */
function updateBackendCards(stats) {
    // target DOM container.
    const container = document.getElementById(
        "backend-grid"
    );

    if (stats.backends.length === 0) {
        showEmptyState(
            container,
            "No backend servers configured."
        );

        return;
    }

    // detached collection of elements for one DOM update.
    const fragment = document.createDocumentFragment();

    for (const backend of stats.backends) {
        fragment.appendChild(
            createBackendCard(
                backend,
                stats.total_requests
            )
        );
    }

    container.replaceChildren(fragment);
}

// ------------------------------------------
// Traffic distribution chart
// ------------------------------------------

/*
 * updateDistributionChart: Render cumulative request shares.
 * Preconditions: Required dashboard elements exist.
 * Postconditions: Render cumulative request shares.
 * Parameters:
 *     stats (IN) - metrics API response.
 * Returns: None.
 */
function updateDistributionChart(stats) {
    // target DOM container.
    const container = document.getElementById(
        "distribution-chart"
    );

    if (stats.backends.length === 0) {
        showEmptyState(
            container,
            "No traffic data available."
        );

        return;
    }

    // detached collection of elements for one DOM update.
    const fragment = document.createDocumentFragment();

    for (const backend of stats.backends) {
        // percentage of assigned requests.
        const share = calculateShare(
            backend.total_requests,
            stats.total_requests
        );

        // distribution row element.
        const row = createElement(
            "div",
            "distribution-row"
        );

        // distribution label container.
        const label = createElement(
            "div",
            "distribution-label"
        );

        label.append(
            createElement(
                "span",
                null,
                backend.name
            ),

            createElement(
                "span",
                null,
                `${formatNumber(backend.total_requests)} requests (${share.toFixed(1)}%)`
            )
        );

        // distribution bar background.
        const track = createElement(
            "div",
            "distribution-track"
        );

        // distribution bar foreground.
        const fill = createElement(
            "div",
            backend.healthy
                ? "distribution-fill"
                : "distribution-fill unhealthy"
        );

        fill.style.width = `${share}%`;

        track.appendChild(fill);

        row.append(label, track);

        fragment.appendChild(row);
    }

    container.replaceChildren(fragment);
}

// ------------------------------------------
// Historical traffic activity chart
// ------------------------------------------

/*
 * updateTrafficHistory: Append a valid rate sample and limit history length.
 * Preconditions: Required dashboard elements exist.
 * Postconditions: Append a valid rate sample and limit history length.
 * Parameters:
 *     rate (IN) - assignments per second or null.
 *     timestamp (IN) - sample time in milliseconds or timestamp string as applicable.
 * Returns: None.
 */
function updateTrafficHistory(rate, timestamp) {
    if (rate === null) {
        return;
    }

    trafficHistory.push({
        rate,
        timestamp
    });

    if (trafficHistory.length > MAX_HISTORY) {
        trafficHistory.shift();
    }
}

/*
 * drawTrafficChart: Render current sample history onto the canvas.
 * Preconditions: Required dashboard elements exist.
 * Postconditions: Render current sample history onto the canvas.
 * Parameters: None.
 * Returns: None.
 */
function drawTrafficChart() {
    // traffic chart drawing surface.
    const canvas = document.getElementById(
        "traffic-chart"
    );

    // two-dimensional drawing context.
    const ctx = canvas.getContext("2d");

    if (!ctx) {
        return;
    }

    // canvas width in pixels.
    const width = canvas.width;
    // canvas height in pixels.
    const height = canvas.height;

    // chart margins in pixels.
    const padding = {
        top: 20,
        right: 20,
        bottom: 35,
        left: 50
    };

    // usable plot width in pixels.
    const chartWidth =
        width - padding.left - padding.right;

    // usable plot height in pixels.
    const chartHeight =
        height - padding.top - padding.bottom;

    ctx.clearRect(0, 0, width, height);

    if (trafficHistory.length === 0) {
        ctx.fillStyle = "#94a3b8";
        ctx.font = "14px Arial";
        ctx.textAlign = "center";

        ctx.fillText(
            "Waiting for traffic samples...",
            width / 2,
            height / 2
        );

        return;
    }

    // largest observed rate or minimum scale.
    const maxRate = Math.max(
        5,
        ...trafficHistory.map(sample => sample.rate)
    );

    // rounded upper axis bound.
    const scaleMax = Math.ceil(maxRate / 5) * 5;

    // Horizontal grid lines.
    ctx.font = "11px Arial";
    ctx.textAlign = "right";

    for (let i = 0; i <= 5; i++) {
        // grid-line rate label.
        const value = (scaleMax / 5) * i;

        // vertical plot coordinate.
        const y =
            padding.top +
            chartHeight -
            (i / 5) * chartHeight;

        ctx.strokeStyle = "#263247";
        ctx.lineWidth = 1;

        ctx.beginPath();
        ctx.moveTo(padding.left, y);
        ctx.lineTo(width - padding.right, y);
        ctx.stroke();

        ctx.fillStyle = "#94a3b8";

        ctx.fillText(
            value.toFixed(0),
            padding.left - 8,
            y + 4
        );
    }

    // Convert rates to chart coordinates.
    // sample positions in canvas coordinates.
    const points = trafficHistory.map(
        (sample, index) => {
            // horizontal plot coordinate.
            const x =
                padding.left +
                (
                    index /
                    Math.max(trafficHistory.length - 1, 1)
                ) * chartWidth;

            // vertical plot coordinate.
            const y =
                padding.top +
                chartHeight -
                (sample.rate / scaleMax) * chartHeight;

            return { x, y };
        }
    );

    // Filled area below the traffic line.
    if (points.length > 1) {
        // area fill gradient.
        const gradient = ctx.createLinearGradient(
            0,
            padding.top,
            0,
            padding.top + chartHeight
        );

        gradient.addColorStop(
            0,
            "rgba(34, 211, 238, 0.30)"
        );

        gradient.addColorStop(
            1,
            "rgba(34, 211, 238, 0.02)"
        );

        ctx.beginPath();

        ctx.moveTo(
            points[0].x,
            padding.top + chartHeight
        );

        for (const point of points) {
            ctx.lineTo(point.x, point.y);
        }

        ctx.lineTo(
            points[points.length - 1].x,
            padding.top + chartHeight
        );

        ctx.closePath();

        ctx.fillStyle = gradient;
        ctx.fill();
    }

    // Traffic activity line.
    ctx.beginPath();

    ctx.moveTo(points[0].x, points[0].y);

    for (const point of points) {
        ctx.lineTo(point.x, point.y);
    }

    ctx.strokeStyle = "#22d3ee";
    ctx.lineWidth = 2.5;
    ctx.lineJoin = "round";
    ctx.stroke();

    // Most recent sample indicator.
    // most recent plotted point.
    const latest = points[points.length - 1];

    ctx.beginPath();
    ctx.arc(latest.x, latest.y, 4, 0, Math.PI * 2);

    ctx.fillStyle = "#22d3ee";
    ctx.fill();

    // Time labels.
    ctx.fillStyle = "#94a3b8";
    ctx.font = "11px Arial";

    ctx.textAlign = "left";

    ctx.fillText(
        formatTime(trafficHistory[0].timestamp),
        padding.left,
        height - 10
    );

    if (trafficHistory.length > 1) {
        ctx.textAlign = "right";

        ctx.fillText(
            formatTime(
                trafficHistory[
                    trafficHistory.length - 1
                ].timestamp
            ),
            width - padding.right,
            height - 10
        );
    }
}

// ------------------------------------------
// Health event history
// ------------------------------------------

/*
 * detectHealthEvents: Compare observed backend health and retain recent changes.
 * Preconditions: Inputs have the expected types.
 * Postconditions: Compare observed backend health and retain recent changes.
 * Parameters:
 *     stats (IN) - metrics API response.
 * Returns: None.
 */
function detectHealthEvents(stats) {
    for (const backend of stats.backends) {
        // backend URL used as lookup key.
        const key = backend.url;

        if (backendHealth.has(key)) {
            // previously observed health flag.
            const previous = backendHealth.get(key);

            if (previous !== backend.healthy) {
                healthEvents.unshift({
                    type: backend.healthy
                        ? "recovery"
                        : "failure",

                    message: backend.healthy
                        ? `${backend.name} recovered and is available for routing`
                        : `${backend.name} became unhealthy and was excluded from routing`,

                    timestamp: stats.timestamp
                });
            }
        }

        backendHealth.set(key, backend.healthy);
    }

    healthEvents = healthEvents.slice(0, MAX_EVENTS);
}

/*
 * renderHealthEvents: Render current browser-local health events.
 * Preconditions: Required dashboard elements exist.
 * Postconditions: Render current browser-local health events.
 * Parameters: None.
 * Returns: None.
 */
function renderHealthEvents() {
    // target DOM container.
    const container = document.getElementById(
        "event-list"
    );

    if (healthEvents.length === 0) {
        showEmptyState(
            container,
            "No health events recorded yet."
        );

        return;
    }

    // detached collection of elements for one DOM update.
    const fragment = document.createDocumentFragment();

    for (const event of healthEvents) {
        // health event row.
        const item = createElement(
            "div",
            `event-item ${event.type}`
        );

        item.append(
            createElement(
                "span",
                "event-dot"
            ),

            createElement(
                "span",
                "event-message",
                event.message
            ),

            createElement(
                "span",
                "event-time",
                formatTime(event.timestamp)
            )
        );

        fragment.appendChild(item);
    }

    container.replaceChildren(fragment);
}

// ------------------------------------------
// Main dashboard update
// ------------------------------------------

/*
 * updateDashboard: Update all panels and reset history when a restart is detected.
 * Preconditions: Required dashboard elements exist.
 * Postconditions: Update all panels and reset history when a restart is detected.
 * Parameters:
 *     stats (IN) - metrics API response.
 * Returns: None.
 */
function updateDashboard(stats) {
    // API observation time in milliseconds.
    const timestamp = new Date(
        stats.timestamp
    ).getTime();

    // Reset history if the load balancer restarted.
    if (
        previousUptime !== null &&
        (
            stats.uptime_seconds < previousUptime ||
            stats.total_requests < previousRequests
        )
    ) {
        previousRequests = null;
        previousTimestamp = null;

        trafficHistory = [];
        healthEvents = [];

        backendHealth.clear();
    }

    previousUptime = stats.uptime_seconds;

    // calculated requests per second or null.
    const rate = calculateRequestRate(
        stats.total_requests,
        timestamp
    );

    updateOverview(stats, rate);
    updateBackendCards(stats);
    updateDistributionChart(stats);

    updateTrafficHistory(rate, timestamp);
    drawTrafficChart();

    detectHealthEvents(stats);
    renderHealthEvents();
}

// ------------------------------------------
// Fetch live statistics
// ------------------------------------------

/*
 * fetchStats: Fetch the API with timeout and update connection status.
 * Preconditions: Required dashboard elements exist.
 * Postconditions: Fetch the API with timeout and update connection status.
 * Parameters: None.
 * Returns: Promise resolving after the fetch attempt.
 */
async function fetchStats() {
    // abort controller for the fetch request.
    const controller = new AbortController();

    // timer aborting a slow request.
    const timeout = setTimeout(
        () => controller.abort(),
        3000
    );

    try {
        // HTTP response from the metrics API.
        const response = await fetch(API_URL, {
            method: "GET",
            cache: "no-store",
            signal: controller.signal
        });

        if (!response.ok) {
            throw new Error(
                `HTTP error: ${response.status}`
            );
        }

        // statistic container or decoded API payload.
        const stats = await response.json();

        updateDashboard(stats);
        setConnectionStatus(true);

    } catch (error) {
        setConnectionStatus(false);

        previousRequests = null;
        previousTimestamp = null;

        console.warn(
            "Unable to retrieve monitoring statistics:",
            error.message
        );

    } finally {
        clearTimeout(timeout);
    }
}

// ------------------------------------------
// Dashboard initialization
// ------------------------------------------

/*
 * pollStats: Schedule the next fetch after the current fetch completes.
 * Preconditions: Required dashboard elements exist.
 * Postconditions: Schedule the next fetch after the current fetch completes.
 * Parameters: None.
 * Returns: Promise resolving after scheduling the next poll.
 */
async function pollStats() {
    await fetchStats();

    // Schedule the next fetch only after this one finishes.
    setTimeout(pollStats, REFRESH_INTERVAL);
}

document.getElementById("clear-events")
    .addEventListener("click", () => {
        healthEvents = [];
        renderHealthEvents();
    });

drawTrafficChart();

if (window.location.protocol === "file:") {
    setText(
        "connection-text",
        "Preview Mode"
    );
} else {
    pollStats();
}
