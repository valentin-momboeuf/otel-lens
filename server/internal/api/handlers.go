package api

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vmomboeuf/otel-lens/server/internal/store"
)

// ConfigPusher is implemented by the OpAMP server to push configs to agents.
type ConfigPusher interface {
	PushConfig(agentID string, configYAML []byte) error
}

// agentSummary is the JSON shape returned by the list endpoint.
type agentSummary struct {
	ID          string            `json:"id"`
	Status      string            `json:"status"`
	ConnectedAt string            `json:"connectedAt"`
	LastSeen    string            `json:"lastSeen"`
	ServiceName string            `json:"serviceName,omitempty"`
	Attributes  map[string]string `json:"attributes,omitempty"`
}

// RegisterRoutes mounts all REST endpoints on the given gin engine.
func RegisterRoutes(r *gin.Engine, st *store.AgentStore, pusher ConfigPusher, hub *Hub) {
	v1 := r.Group("/api/v1")

	v1.GET("/agents", listAgents(st))
	v1.GET("/agents/:id", getAgent(st))
	v1.GET("/agents/:id/config", getAgentConfig(st))
	v1.PUT("/agents/:id/config", pushAgentConfig(st, pusher))
	v1.GET("/agents/:id/health", getAgentHealth(st))

	// WebSocket endpoint for real-time UI updates.
	v1.GET("/events", func(c *gin.Context) {
		hub.ServeWS(c.Writer, c.Request)
	})
}

func listAgents(st *store.AgentStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		agents := st.List()
		out := make([]agentSummary, 0, len(agents))
		for _, a := range agents {
			out = append(out, toSummary(a))
		}
		c.JSON(http.StatusOK, out)
	}
}

func getAgent(st *store.AgentStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		a := st.Get(c.Param("id"))
		if a == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
			return
		}
		c.JSON(http.StatusOK, toDetail(a))
	}
}

func getAgentConfig(st *store.AgentStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		a := st.Get(c.Param("id"))
		if a == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
			return
		}
		if a.EffectiveConfig == nil || a.EffectiveConfig.ConfigMap == nil {
			c.JSON(http.StatusOK, gin.H{"config": ""})
			return
		}
		// Return the first config file as raw YAML (usually "collector").
		for key, file := range a.EffectiveConfig.ConfigMap.ConfigMap {
			c.JSON(http.StatusOK, gin.H{"key": key, "config": string(file.Body)})
			return
		}
		c.JSON(http.StatusOK, gin.H{"config": ""})
	}
}

func pushAgentConfig(st *store.AgentStore, pusher ConfigPusher) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if st.Get(id) == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
			return
		}
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "cannot read body"})
			return
		}
		if err := pusher.PushConfig(id, body); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "pushed"})
	}
}

func getAgentHealth(st *store.AgentStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		a := st.Get(c.Param("id"))
		if a == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
			return
		}
		if a.Health == nil {
			c.JSON(http.StatusOK, gin.H{"healthy": nil})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"healthy":            a.Health.Healthy,
			"lastError":          a.Health.LastError,
			"startTimeUnixNano":  a.Health.StartTimeUnixNano,
			"statusTimeUnixNano": a.Health.StatusTimeUnixNano,
		})
	}
}

// --- shape helpers ---

func toSummary(a *store.AgentState) agentSummary {
	s := agentSummary{
		ID:          a.ID,
		Status:      a.Status,
		ConnectedAt: a.ConnectedAt.UTC().Format("2006-01-02T15:04:05Z"),
		LastSeen:    a.LastSeen.UTC().Format("2006-01-02T15:04:05Z"),
	}
	if a.Description != nil {
		for _, attr := range a.Description.IdentifyingAttributes {
			if attr.Key == "service.name" {
				s.ServiceName = attr.Value.GetStringValue()
			}
		}
	}
	return s
}

func toDetail(a *store.AgentState) gin.H {
	detail := gin.H{
		"id":          a.ID,
		"status":      a.Status,
		"connectedAt": a.ConnectedAt.UTC().Format("2006-01-02T15:04:05Z"),
		"lastSeen":    a.LastSeen.UTC().Format("2006-01-02T15:04:05Z"),
	}
	if a.Description != nil {
		attrs := make(map[string]string)
		for _, attr := range a.Description.IdentifyingAttributes {
			attrs[attr.Key] = attr.Value.GetStringValue()
		}
		for _, attr := range a.Description.NonIdentifyingAttributes {
			attrs[attr.Key] = attr.Value.GetStringValue()
		}
		detail["attributes"] = attrs
	}
	return detail
}
