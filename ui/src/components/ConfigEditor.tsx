import { useState } from "react";
import { api } from "../api/client";

interface Props {
  agentId: string;
  initialValue: string;
}

export function ConfigEditor({ agentId, initialValue }: Props) {
  const [value, setValue] = useState(initialValue);
  const [status, setStatus] = useState<"idle" | "pushing" | "ok" | "error">("idle");
  const [error, setError] = useState("");

  async function handlePush() {
    setStatus("pushing");
    setError("");
    try {
      await api.pushConfig(agentId, value);
      setStatus("ok");
    } catch (e) {
      setError(String(e));
      setStatus("error");
    }
  }

  const statusLabel: Record<typeof status, string> = {
    idle: "",
    pushing: "Pushing…",
    ok: "Config pushed successfully",
    error: `Error: ${error}`,
  };

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 12 }}>
      <textarea
        value={value}
        onChange={(e) => {
          setValue(e.target.value);
          setStatus("idle");
        }}
        rows={24}
        spellCheck={false}
        style={{ fontSize: 12, lineHeight: 1.6 }}
      />
      <div style={{ display: "flex", alignItems: "center", gap: 12 }}>
        <button onClick={handlePush} disabled={status === "pushing"}>
          Push config
        </button>
        {statusLabel[status] && (
          <span
            style={{
              fontSize: 12,
              color: status === "error" ? "var(--red)" : status === "ok" ? "var(--green)" : "var(--text-muted)",
            }}
          >
            {statusLabel[status]}
          </span>
        )}
      </div>
    </div>
  );
}
