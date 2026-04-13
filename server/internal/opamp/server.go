package opamp

import (
	"context"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/open-telemetry/opamp-go/protobufs"
	"github.com/open-telemetry/opamp-go/server"
	"github.com/open-telemetry/opamp-go/server/types"
	"github.com/vmomboeuf/otel-lens/server/internal/store"
)

// Notifier is implemented by the event hub to broadcast state changes to UI clients.
type Notifier interface {
	BroadcastAgentEvent(eventType, agentID string)
}

// Server wraps opamp-go and owns agent lifecycle callbacks.
type Server struct {
	store    *store.AgentStore
	notifier Notifier
	opamp    server.OpAMPServer

	mu        sync.Mutex
	connIndex map[types.Connection]string // conn → agentID
}

// New creates a Server. Call Start to begin accepting agents.
func New(st *store.AgentStore, n Notifier) *Server {
	s := &Server{
		store:     st,
		notifier:  n,
		connIndex: make(map[types.Connection]string),
	}
	s.opamp = server.New(nil)
	return s
}

// Start launches the OpAMP WebSocket server on the given endpoint (e.g. ":4320").
func (s *Server) Start(listenEndpoint string) error {
	return s.opamp.Start(server.StartSettings{
		Settings: server.Settings{
			Callbacks: server.CallbacksStruct{
				OnConnectingFunc: s.onConnecting,
			},
		},
		ListenEndpoint: listenEndpoint,
	})
}

// PushConfig sends new YAML config to a specific agent over its WebSocket connection.
// If the agent is not currently connected the config is stored and will be sent on reconnect.
func (s *Server) PushConfig(agentID string, configYAML []byte) error {
	rc := &protobufs.AgentRemoteConfig{
		Config: &protobufs.AgentConfigMap{
			ConfigMap: map[string]*protobufs.AgentConfigFile{
				"collector": {
					Body:        configYAML,
					ContentType: "text/yaml",
				},
			},
		},
	}
	s.store.SetRemoteConfig(agentID, rc)

	s.mu.Lock()
	var target types.Connection
	for conn, id := range s.connIndex {
		if id == agentID {
			target = conn
			break
		}
	}
	s.mu.Unlock()

	if target == nil {
		return nil // agent offline — config queued, will be pushed on next connect
	}
	return target.Send(context.Background(), &protobufs.ServerToAgent{
		RemoteConfig: rc,
	})
}

// --- opamp-go callbacks ---

// onConnecting is called for every new incoming connection.
// We return a shared ConnectionCallbacks implementation.
func (s *Server) onConnecting(_ *http.Request) types.ConnectionResponse {
	return types.ConnectionResponse{
		Accept: true,
		ConnectionCallbacks: server.ConnectionCallbacksStruct{
			OnConnectedFunc:       s.onConnected,
			OnMessageFunc:         s.onMessage,
			OnConnectionCloseFunc: s.onConnectionClose,
		},
	}
}

func (s *Server) onConnected(_ context.Context, conn types.Connection) {
	// Agent ID is not yet known here — resolved on first message.
	log.Printf("opamp: new connection from %s", conn.Connection().RemoteAddr())
}

func (s *Server) onMessage(ctx context.Context, conn types.Connection, msg *protobufs.AgentToServer) *protobufs.ServerToAgent {
	agentID := s.resolveAgentID(conn, msg)

	existing := s.store.Get(agentID)
	if existing == nil {
		s.store.Upsert(&store.AgentState{
			ID:          agentID,
			Status:      "connected",
			ConnectedAt: time.Now(),
			LastSeen:    time.Now(),
		})
		s.notifier.BroadcastAgentEvent("agent_connected", agentID)
		log.Printf("opamp: agent registered id=%s", agentID)
	}

	s.store.UpdateFromMessage(agentID, msg.AgentDescription, msg.EffectiveConfig, msg.Health)
	s.notifier.BroadcastAgentEvent("agent_updated", agentID)

	// If a remote config is queued for this agent, send it in the response.
	state := s.store.Get(agentID)
	if state != nil && state.RemoteConfig != nil {
		return &protobufs.ServerToAgent{RemoteConfig: state.RemoteConfig}
	}
	return &protobufs.ServerToAgent{}
}

func (s *Server) onConnectionClose(conn types.Connection) {
	s.mu.Lock()
	agentID, ok := s.connIndex[conn]
	delete(s.connIndex, conn)
	s.mu.Unlock()

	if !ok {
		return
	}
	s.store.SetStatus(agentID, "disconnected")
	s.notifier.BroadcastAgentEvent("agent_disconnected", agentID)
	log.Printf("opamp: agent disconnected id=%s", agentID)
}

// resolveAgentID returns the agent ID for this connection.
// On first call for a given connection it parses the InstanceUid from the message
// (or generates a UUID) and registers it in the connection index.
func (s *Server) resolveAgentID(conn types.Connection, msg *protobufs.AgentToServer) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	if id, ok := s.connIndex[conn]; ok {
		return id
	}

	var agentID string
	if len(msg.InstanceUid) == 16 {
		agentID = uuid.Must(uuid.FromBytes(msg.InstanceUid)).String()
	} else {
		agentID = uuid.NewString()
	}
	s.connIndex[conn] = agentID
	return agentID
}
