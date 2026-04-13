import { useEffect, useState } from "react";
import { useParams, Link } from "react-router-dom";
import { api, AgentDetail as IAgentDetail, AgentHealth, AgentConfig, eventStream } from "../api/client";
import { StatusBadge } from "../components/StatusBadge";
import { ConfigEditor } from "../components/ConfigEditor";

type Tab = "config" | "health" | "info";

export function AgentDetail() {
  const { id } = useParams<{ id: string }>();
  const [agent, setAgent] = useState<IAgentDetail | null>(null);
  const [health, setHealth] = useState<AgentHealth | null>(null);
  const [config, setConfig] = useState<AgentConfig | null>(null);
  const [tab, setTab] = useState<Tab>("config");
  const [error, setError] = useState("");

  useEffect(() => {
    if (!id) return;

    async function load() {
      try {
        const [a, h, c] = await Promise.all([
          api.getAgent(id!),
          api.getHealth(id!),
          api.getConfig(id!),
        ]);
        setAgent(a);
        setHealth(h);
        setConfig(c);
      } catch (e) {
        setError(String(e));
      }
    }

    load();

    const unsub = eventStream.onEvent((evt) => {
      if (evt.agentId === id) load();
    });
    return unsub;
  }, [id]);

  if (error) return <p style={{ color: "var(--red)" }}>{error}</p>;
  if (!agent) return <p style={{ color: "var(--text-muted)" }}>Loading…</p>;

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 20 }}>
      {/* Header */}
      <div style={{ display: "flex", alignItems: "center", gap: 12 }}>
        <Link to="/" style={{ color: "var(--text-muted)", fontSize: 13 }}>
          ← Agents
        </Link>
        <span style={{ color: "var(--border)" }}>/</span>
        <h2 style={{ fontSize: 18, fontWeight: 600 }}>
          {agent.attributes?.["service.name"] ?? agent.id}
        </h2>
        <StatusBadge status={agent.status} />
      </div>

      {/* Tabs */}
      <div style={{ display: "flex", gap: 4, borderBottom: "1px solid var(--border)", paddingBottom: 8 }}>
        {(["config", "health", "info"] as Tab[]).map((t) => (
          <button
            key={t}
            onClick={() => setTab(t)}
            style={{
              background: tab === t ? "var(--accent)" : "transparent",
              color: tab === t ? "#fff" : "var(--text-muted)",
              border: "1px solid",
              borderColor: tab === t ? "var(--accent)" : "var(--border)",
            }}
          >
            {t.charAt(0).toUpperCase() + t.slice(1)}
          </button>
        ))}
      </div>

      {/* Tab content */}
      {tab === "config" && (
        <div>
          {config ? (
            <ConfigEditor agentId={agent.id} initialValue={config.config} />
          ) : (
            <p style={{ color: "var(--text-muted)" }}>No effective config reported yet.</p>
          )}
        </div>
      )}

      {tab === "health" && (
        <div className="card" style={{ display: "flex", flexDirection: "column", gap: 12 }}>
          {health ? (
            <>
              <Row label="Healthy" value={health.healthy === null ? "unknown" : String(health.healthy)} />
              {health.lastError && <Row label="Last error" value={health.lastError} />}
              {health.startTimeUnixNano != null && (
                <Row
                  label="Started"
                  value={new Date(health.startTimeUnixNano / 1e6).toLocaleString()}
                />
              )}
              {health.statusTimeUnixNano != null && (
                <Row
                  label="Status at"
                  value={new Date(health.statusTimeUnixNano / 1e6).toLocaleString()}
                />
              )}
            </>
          ) : (
            <p style={{ color: "var(--text-muted)" }}>No health data reported.</p>
          )}
        </div>
      )}

      {tab === "info" && (
        <div className="card" style={{ display: "flex", flexDirection: "column", gap: 10 }}>
          <Row label="Agent ID" value={agent.id} mono />
          <Row label="Status" value={agent.status} />
          <Row label="Connected at" value={new Date(agent.connectedAt).toLocaleString()} />
          <Row label="Last seen" value={new Date(agent.lastSeen).toLocaleString()} />
          {agent.attributes &&
            Object.entries(agent.attributes).map(([k, v]) => (
              <Row key={k} label={k} value={v} />
            ))}
        </div>
      )}
    </div>
  );
}

function Row({ label, value, mono = false }: { label: string; value: string; mono?: boolean }) {
  return (
    <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
      <span style={{ color: "var(--text-muted)", minWidth: 160, fontSize: 13 }}>{label}</span>
      <span style={{ fontFamily: mono ? "monospace" : undefined, fontSize: 13 }}>{value}</span>
    </div>
  );
}
