
// ==========================================
// GoBalancer - Monitoring Dashboard
// ==========================================

"use strict";

const API_URL = "/admin/stats";
const REFRESH_INTERVAL = 1000;
const MAX_HISTORY = 60;
const MAX_EVENTS = 30;

// Dashboard state.
let previousRequests = null;
let previousTimestamp = null;
let previousUptime = null;

const backendHealth = new Map();

let trafficHistory = [];
let healthEvents = [];

// ------------------------------------------
// Utility functions
// ------------------------------------------

function setText(id, value) {
    document.getElementById(id).textContent = value;
}

function formatNumber(value) {
    return Number(value).toLocaleString();
}

function formatUptime(seconds) {
    seconds = Math.max(0, Math.floor(seconds));

    const hours = Math.floor(seconds / 3600);
    const minutes = Math.floor((seconds % 3600) / 60);
    const remaining = seconds % 60;

    return [hours, minutes, remaining]
        .map(value => String(value).padStart(2, "0"))
        .join(":");
}

function formatAlgorithm(algorithm) {
    const names = {
        "round-robin": "Round Robin",
        "weighted-round-robin": "Weighted Round Robin",
        "least-connections": "Least Connections"
    };

    return names[algorithm] || algorithm;
}

function formatTime(timestamp) {
    return new Date(timestamp).toLocaleTimeString();
}

function createElement(tag, className, text) {
    const element = document.createElement(tag);

    if (className) {
        element.className = className;
    }

    if (text !== undefined) {
        element.textContent = text;
    }

    return element;
}

function calculateShare(requests, total) {
    if (total <= 0) {
        return 0;
    }

    return (requests / total) * 100;
}

function showEmptyState(container, message) {
    container.replaceChildren(
        createElement("p", "empty-state", message)
    );
}

// ------------------------------------------
// Connection status
// ------------------------------------------

function setConnectionStatus(online) {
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

function calculateRequestRate(total, timestamp) {
    let rate = null;

    if (
        previousRequests !== null &&
        previousTimestamp !== null
    ) {
        const elapsedSeconds =
            (timestamp - previousTimestamp) / 1000;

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

function createBackendStat(label, value) {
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

function createBackendCard(backend, totalRequests) {
    const healthClass = backend.healthy
        ? "healthy"
        : "unhealthy";

    const card = createElement(
        "article",
        `backend-card ${healthClass}`
    );

    // Backend name and address.
    const header = createElement(
        "div",
        "backend-header"
    );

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

    const badge = createElement(
        "span",
        `health-badge ${healthClass}`,
        backend.healthy ? "Healthy" : "Offline"
    );

    header.append(identity, badge);

    // Backend statistics.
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
    const share = calculateShare(
        backend.total_requests,
        totalRequests
    );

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

    const progressBar = createElement(
        "div",
        "progress-bar"
    );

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

function updateBackendCards(stats) {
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

function updateDistributionChart(stats) {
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

    const fragment = document.createDocumentFragment();

    for (const backend of stats.backends) {
        const share = calculateShare(
            backend.total_requests,
            stats.total_requests
        );

        const row = createElement(
            "div",
            "distribution-row"
        );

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

        const track = createElement(
            "div",
            "distribution-track"
        );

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

function drawTrafficChart() {
    const canvas = document.getElementById(
        "traffic-chart"
    );

    const ctx = canvas.getContext("2d");

    if (!ctx) {
        return;
    }

    const width = canvas.width;
    const height = canvas.height;

    const padding = {
        top: 20,
        right: 20,
        bottom: 35,
        left: 50
    };

    const chartWidth =
        width - padding.left - padding.right;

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

    const maxRate = Math.max(
        5,
        ...trafficHistory.map(sample => sample.rate)
    );

    const scaleMax = Math.ceil(maxRate / 5) * 5;

    // Horizontal grid lines.
    ctx.font = "11px Arial";
    ctx.textAlign = "right";

    for (let i = 0; i <= 5; i++) {
        const value = (scaleMax / 5) * i;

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
    const points = trafficHistory.map(
        (sample, index) => {
            const x =
                padding.left +
                (
                    index /
                    Math.max(trafficHistory.length - 1, 1)
                ) * chartWidth;

            const y =
                padding.top +
                chartHeight -
                (sample.rate / scaleMax) * chartHeight;

            return { x, y };
        }
    );

    // Filled area below the traffic line.
    if (points.length > 1) {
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

function detectHealthEvents(stats) {
    for (const backend of stats.backends) {
        const key = backend.url;

        if (backendHealth.has(key)) {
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

function renderHealthEvents() {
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

    const fragment = document.createDocumentFragment();

    for (const event of healthEvents) {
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

function updateDashboard(stats) {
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

async function fetchStats() {
    const controller = new AbortController();

    const timeout = setTimeout(
        () => controller.abort(),
        3000
    );

    try {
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
