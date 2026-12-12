const $ = (id) => document.getElementById(id);

async function request(url, options = {}) {
    const response = await fetch(url, {
        ...options,
        headers: {
            "Content-Type": "application/json",
            ...options.headers
        }
    });

    if (!response.ok) {
        throw new Error(await response.text());
    }

    return response.json();
}

function addCell(row, value, className = "") {
    const cell = document.createElement("td");
    cell.textContent = value ?? "";
    if (className) cell.className = className;
    row.appendChild(cell);
    return cell;
}

async function loadRules() {
    try {
        const rules = await request("/api/rules");
        const list = $("rules-list");
        list.replaceChildren();

        $("rule-count").textContent = rules.length;

        for (const rule of rules) {
            const row = document.createElement("tr");

            addCell(row, rule.domain);
            addCell(row, rule.action, rule.action);

            const cell = document.createElement("td");
            const button = document.createElement("button");
            button.textContent = "Remove";

            button.addEventListener("click", async () => {
                try {
                    await request("/api/rules", {
                        method: "DELETE",
                        body: JSON.stringify({ domain: rule.domain })
                    });
                    await refresh();
                } catch (error) {
                    alert(error.message);
                }
            });

            cell.appendChild(button);
            row.appendChild(cell);
            list.appendChild(row);
        }
    } catch (error) {
        console.error("Rules:", error);
    }
}

async function loadLogs() {
    try {
        const logs = await request("/api/logs");
        const list = $("logs-list");
        list.replaceChildren();

        let blocked = 0;
        let allowed = 0;

        for (const entry of logs) {
            if (entry.action === "blocked") blocked++;
            if (entry.action === "allowed") allowed++;

            const row = document.createElement("tr");
            addCell(row, new Date(entry.time).toLocaleString());
            addCell(row, entry.domain);
            addCell(row, entry.action, entry.action === "blocked" ? "block" : "allow");
            addCell(row, entry.client);

            list.appendChild(row);
        }

        $("blocked-count").textContent = blocked;
        $("allowed-count").textContent = allowed;
    } catch (error) {
        console.error("Logs:", error);
    }
}

$("rule-form").addEventListener("submit", async (event) => {
    event.preventDefault();

    const domain = $("domain").value.trim();
    const action = $("action").value;

    try {
        await request("/api/rules", {
            method: "POST",
            body: JSON.stringify({ domain, action })
        });

        $("domain").value = "";
        await refresh();
    } catch (error) {
        alert(error.message);
    }
});

async function refresh() {
    await Promise.all([loadRules(), loadLogs()]);
}

refresh();
