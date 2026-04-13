import { useEffect, useState, useCallback } from "react";
import { api, AgentSummary, eventStream } from "../api/client";
import { AgentCard } from "../components/AgentCard";

export function Dashboard() {
  const [agents, setAgents] = useState<AgentSummary[]>([]);
  const [filter, setFilter] = useState("");
  const [loading, setLoading] = useState(true);

  const refresh = useCallback(() => {
    api.listAgents().then((list) => {
      setAgents(list);
      setLoading(false);
    });
  }, []);

  useEffect(() => {
    refresh();

    // Connect the event stream and re-fetch the list on any agent event.
    eventStream.connect();
    const unsub = eventStream.onEvent(() => refresh());
    return () => {
      unsub();
      // Keep the stream open — other pages may use it.
    };
  }, [refresh]);

  const visible = agents.filter((a) => {
    if (!filter) return true;
    const q = filter.toLowerCase();
    return (
      a.id.toLowerCase().includes(q) ||
      (a.serviceName ?? "").toLowerCase().includes(q) ||
      a.status.includes(q)
    );
  });

  const connected = agents.filter((a) => a.status === "connected").length;

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 20 }}>
      <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
        <div>
          <h2 style={{ fontSize: 18, fontWeight: 600, marginBottom: 4 }}>Agents</h2>
          <span style={{ color: "var(--text-muted)", fontSize: 13 }}>
            {connected} connected / {agents.length} total
          </span>
        </div>
        <input
          type="search"
          placeholder="Filter by name, ID, status…"
          value={filter}
          onChange={(e) => setFilter(e.target.value)}
          style={{ width: 260 }}
        />
      </div>

      {loading && <p style={{ color: "var(--text-muted)" }}>Loading…</p>}

      {!loading && visible.length === 0 && (
        <p style={{ color: "var(--text-muted)" }}>
          {agents.length === 0
            ? "No agents connected yet. Configure your OTel Collector with the OpAMP extension pointing to ws://<server>:4320/v1/opamp."
            : "No agents match the current filter."}
        </p>
      )}

      <div
        style={{
          display: "grid",
          gridTemplateColumns: "repeat(auto-fill, minmax(280px, 1fr))",
          gap: 16,
        }}
      >
        {visible.map((a) => (
          <AgentCard key={a.id} agent={a} />
        ))}
      </div>
    </div>
  );
}
