package store

import (
	"sync"
	"time"

	"github.com/open-telemetry/opamp-go/protobufs"
)

// AgentState holds the last known state of a connected agent.
type AgentState struct {
	ID              string
	Status          string // "connected" | "disconnected"
	Description     *protobufs.AgentDescription
	EffectiveConfig *protobufs.EffectiveConfig
	RemoteConfig    *protobufs.AgentRemoteConfig
	Health          *protobufs.ComponentHealth
	ConnectedAt     time.Time
	LastSeen        time.Time
}

// AgentStore is a thread-safe in-memory registry of agent states.
type AgentStore struct {
	mu     sync.RWMutex
	agents map[string]*AgentState
}

// New returns an empty AgentStore.
func New() *AgentStore {
	return &AgentStore{agents: make(map[string]*AgentState)}
}

// Upsert creates or replaces the state for the given agent ID.
func (s *AgentStore) Upsert(state *AgentState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.agents[state.ID] = state
}

// Get returns the state for the given agent ID, or nil if unknown.
func (s *AgentStore) Get(id string) *AgentState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.agents[id]
}

// List returns a snapshot of all agent states.
func (s *AgentStore) List() []*AgentState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*AgentState, 0, len(s.agents))
	for _, a := range s.agents {
		out = append(out, a)
	}
	return out
}

// SetStatus updates the connection status and last-seen timestamp for an agent.
func (s *AgentStore) SetStatus(id, status string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if a, ok := s.agents[id]; ok {
		a.Status = status
		a.LastSeen = time.Now()
	}
}

// UpdateFromMessage applies fields from an AgentToServer message onto the stored state.
func (s *AgentStore) UpdateFromMessage(id string, desc *protobufs.AgentDescription, cfg *protobufs.EffectiveConfig, health *protobufs.ComponentHealth) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.agents[id]
	if !ok {
		return
	}
	if desc != nil {
		a.Description = desc
	}
	if cfg != nil {
		a.EffectiveConfig = cfg
	}
	if health != nil {
		a.Health = health
	}
	a.LastSeen = time.Now()
}

// SetRemoteConfig stores the config that was pushed to an agent.
func (s *AgentStore) SetRemoteConfig(id string, rc *protobufs.AgentRemoteConfig) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if a, ok := s.agents[id]; ok {
		a.RemoteConfig = rc
	}
}
