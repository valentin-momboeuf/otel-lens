const BASE = "/api/v1";

export interface AgentSummary {
  id: string;
  status: "connected" | "disconnected";
  connectedAt: string;
  lastSeen: string;
  serviceName?: string;
}

export interface AgentDetail extends AgentSummary {
  attributes?: Record<string, string>;
}

export interface AgentHealth {
  healthy: boolean | null;
  lastError?: string;
  startTimeUnixNano?: number;
  statusTimeUnixNano?: number;
}

export interface AgentConfig {
  key?: string;
  config: string;
}

async function fetchJSON<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, init);
  if (!res.ok) {
    const err = await res.text();
    throw new Error(`${res.status} ${err}`);
  }
  return res.json() as Promise<T>;
}

export const api = {
  listAgents: () => fetchJSON<AgentSummary[]>(`${BASE}/agents`),

  getAgent: (id: string) => fetchJSON<AgentDetail>(`${BASE}/agents/${id}`),

  getConfig: (id: string) => fetchJSON<AgentConfig>(`${BASE}/agents/${id}/config`),

  pushConfig: (id: string, yaml: string) =>
    fetchJSON<{ status: string }>(`${BASE}/agents/${id}/config`, {
      method: "PUT",
      headers: { "Content-Type": "text/plain" },
      body: yaml,
    }),

  getHealth: (id: string) => fetchJSON<AgentHealth>(`${BASE}/agents/${id}/health`),
};

// --- WebSocket event stream ---

export type EventType = "agent_connected" | "agent_updated" | "agent_disconnected";

export interface AgentEvent {
  type: EventType;
  agentId: string;
}

export type EventCallback = (event: AgentEvent) => void;

export class EventStream {
  private ws: WebSocket | null = null;
  private handlers: EventCallback[] = [];

  connect(): void {
    const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
    const url = `${protocol}//${window.location.host}/api/v1/events`;
    this.ws = new WebSocket(url);

    this.ws.onmessage = (e) => {
      try {
        const event = JSON.parse(e.data) as AgentEvent;
        this.handlers.forEach((h) => h(event));
      } catch {
        // ignore malformed frames
      }
    };

    this.ws.onclose = () => {
      // Reconnect after 2 s on unexpected close.
      setTimeout(() => this.connect(), 2000);
    };
  }

  onEvent(handler: EventCallback): () => void {
    this.handlers.push(handler);
    return () => {
      this.handlers = this.handlers.filter((h) => h !== handler);
    };
  }

  disconnect(): void {
    this.ws?.close();
    this.ws = null;
  }
}

// Singleton stream shared across the app.
export const eventStream = new EventStream();
