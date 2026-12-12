"use strict";

const $ = (id) => document.getElementById(id);

const state = {
    rules: [],
    logs: [],
    noticeTimer: null
};

async function request(url, options = {}) {
    const response = await fetch(url, {
        ...options,
        headers: {
            ...(options.body ? { "Content-Type": "application/json" } : {}),
            ...options.headers
        },
        cache: "no-store"
    });

    const text = await response.text();

    let data = {};

    if (text) {
        try {
            data = JSON.parse(text);
        } catch {
            throw new Error("The server returned an invalid response.");
        }
    }

    if (!response.ok) {
        throw new Error(data.error || `Request failed (${response.status})`);
    }

    return data;
}

function showNotice(message, type = "error") {
    const notice = $("notice");

    notice.textContent = message;
    notice.className = `notice ${type}`;
    notice.hidden = false;

    clearTimeout(state.noticeTimer);

    state.noticeTimer = setTimeout(() => {
        notice.hidden = true;
    }, 5000);
}

function setHealth(online) {
    const indicator = $("health-indicator");
    const label = $("health-label");

    indicator.className = online
        ? "indicator online"
        : "indicator offline";

    label.textContent = online
        ? "Service online"
        : "Service unavailable";
}

function addCell(row, value, className = "") {
    const cell = document.createElement("td");

    cell.textContent = value == null ? "" : String(value);

    if (className) {
        cell.className = className;
    }

    row.appendChild(cell);
    return cell;
}

function emptyRow(target, columns, message) {
    const row = document.createElement("tr");
    const cell = addCell(row, message, "empty");

    cell.colSpan = columns;
    target.replaceChildren(row);
}

async function checkHealth() {
    try {
        await request("/api/health");
        setHealth(true);
        return true;
    } catch {
        setHealth(false);
        return false;
    }
}

async function loadRules() {
    const list = $("rules-list");

    try {
        const data = await request("/api/rules");
        state.rules = Array.isArray(data.rules) ? data.rules : [];

        $("rule-count").textContent = state.rules.length;

        renderRules();
    } catch (error) {
        emptyRow(list, 3, "Unable to load rules.");
        throw error;
    }
}

function renderRules() {
    const list = $("rules-list");
    const query = $("rules-search").value.trim().toLowerCase();

    const filtered = state.rules.filter((rule) =>
        String(rule.domain || "").toLowerCase().includes(query)
    );

    if (!filtered.length) {
        emptyRow(
            list,
            3,
            query ? "No matching rules found." : "No rules configured yet."
        );
        return;
    }

    const fragment = document.createDocumentFragment();

    for (const rule of filtered) {
        const row = document.createElement("tr");

        addCell(row, rule.domain);

        const actionClass = rule.action === "block" ? "block" : "allow";
        addCell(row, rule.action, `action-label ${actionClass}`);

        const operation = document.createElement("td");
        const button = document.createElement("button");

        button.type = "button";
        button.textContent = "Remove";
        button.className = "button danger small";

        button.addEventListener("click", async () => {
            if (!confirm(`Remove the rule for ${rule.domain}?`)) {
                return;
            }

            button.disabled = true;

            try {
                await request(
                    `/api/rules?domain=${encodeURIComponent(rule.domain)}`,
                    { method: "DELETE" }
                );

                showNotice("Rule removed successfully.", "success");
                await loadRules();
            } catch (error) {
                showNotice(error.message);
                button.disabled = false;
            }
        });

        operation.appendChild(button);
        row.appendChild(operation);

        fragment.appendChild(row);
    }

    list.replaceChildren(fragment);
}

async function loadLogs() {
    const list = $("logs-list");

    try {
        const data = await request("/api/logs?limit=100");
        state.logs = Array.isArray(data.logs) ? data.logs : [];

        let blocked = 0;
        let allowed = 0;

        for (const entry of state.logs) {
            if (entry.action === "blocked") blocked++;
            if (entry.action === "allowed") allowed++;
        }

        $("blocked-count").textContent = blocked;
        $("allowed-count").textContent = allowed;

        renderLogs();
    } catch (error) {
        emptyRow(list, 4, "Unable to load DNS activity.");
        throw error;
    }
}

function renderLogs() {
    const list = $("logs-list");
    const query = $("logs-search").value.trim().toLowerCase();

    const filtered = state.logs.filter((entry) => {
        const domain = String(entry.domain || "").toLowerCase();
        const client = String(entry.client || "").toLowerCase();

        return domain.includes(query) || client.includes(query);
    });

    if (!filtered.length) {
        emptyRow(
            list,
            4,
            query ? "No matching activity found." : "No DNS activity recorded yet."
        );
        return;
    }

    const fragment = document.createDocumentFragment();

    for (const entry of filtered) {
        const row = document.createElement("tr");

        const date = entry.time ? new Date(entry.time) : null;

        const formattedTime =
            date && !Number.isNaN(date.getTime())
                ? date.toLocaleString()
                : "Unknown";

        addCell(row, formattedTime);
        addCell(row, entry.domain || "—");

        const actionClass =
            entry.action === "blocked" ? "block" : "allow";

        addCell(
            row,
            entry.action || "unknown",
            `action-label ${actionClass}`
        );

        addCell(row, entry.client || "—");

        fragment.appendChild(row);
    }

    list.replaceChildren(fragment);
}

async function refresh() {
    const results = await Promise.allSettled([
        checkHealth(),
        loadRules(),
        loadLogs()
    ]);

    const failures = results.filter(
        (result) => result.status === "rejected"
    );

    if (failures.length) {
        showNotice(
            "Some dashboard data could not be loaded. Check service status and refresh.",
            "error"
        );
    }
}

$("rule-form").addEventListener("submit", async (event) => {
    event.preventDefault();

    const domain = $("domain").value.trim();
    const action = $("action").value;
    const button = $("add-rule");

    if (!domain) {
        showNotice("Enter a domain first.");
        return;
    }

    button.disabled = true;
    button.textContent = "Adding...";

    try {
        await request("/api/rules", {
            method: "POST",
            body: JSON.stringify({ domain, action })
        });

        $("domain").value = "";

        showNotice("Rule added successfully.", "success");

        await loadRules();
    } catch (error) {
        showNotice(error.message);
    } finally {
        button.disabled = false;
        button.textContent = "Add rule";
    }
});

$("rules-search").addEventListener("input", renderRules);
$("logs-search").addEventListener("input", renderLogs);

$("refresh-all").addEventListener("click", refresh);

$("refresh-rules").addEventListener("click", async () => {
    try {
        await loadRules();
        showNotice("Rules refreshed.", "success");
    } catch (error) {
        showNotice(error.message);
    }
});

$("refresh-logs").addEventListener("click", async () => {
    try {
        await loadLogs();
        showNotice("Activity refreshed.", "success");
    } catch (error) {
        showNotice(error.message);
    }
});

document.querySelectorAll(".nav-link").forEach((link) => {
    link.addEventListener("click", () => {
        document.querySelectorAll(".nav-link").forEach((item) => {
            item.classList.remove("active");
        });

        link.classList.add("active");
    });
});

refresh();
