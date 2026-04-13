import { Link } from "react-router-dom";
import { AgentSummary } from "../api/client";
import { StatusBadge } from "./StatusBadge";

interface Props {
  agent: AgentSummary;
}

export function AgentCard({ agent }: Props) {
  const lastSeen = new Date(agent.lastSeen).toLocaleString();

  return (
    <Link to={`/agents/${agent.id}`} style={{ textDecoration: "none" }}>
      <div
        className="card"
        style={{
          display: "flex",
          flexDirection: "column",
          gap: 10,
          cursor: "pointer",
          transition: "border-color 0.15s",
        }}
        onMouseEnter={(e) =>
          ((e.currentTarget as HTMLElement).style.borderColor = "var(--accent)")
        }
        onMouseLeave={(e) =>
          ((e.currentTarget as HTMLElement).style.borderColor = "var(--border)")
        }
      >
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start" }}>
          <div>
            <div style={{ fontWeight: 600, marginBottom: 2 }}>
              {agent.serviceName ?? "Unknown service"}
            </div>
            <div style={{ fontSize: 11, color: "var(--text-muted)", fontFamily: "monospace" }}>
              {agent.id.slice(0, 18)}…
            </div>
          </div>
          <StatusBadge status={agent.status} />
        </div>
        <div style={{ fontSize: 12, color: "var(--text-muted)" }}>
          Last seen: {lastSeen}
        </div>
      </div>
    </Link>
  );
}
