package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vmomboeuf/otel-lens/server/internal/api"
	opampserver "github.com/vmomboeuf/otel-lens/server/internal/opamp"
	"github.com/vmomboeuf/otel-lens/server/internal/store"
)

//go:embed ui/dist
var uiFS embed.FS

func main() {
	st := store.New()
	hub := api.NewHub()
	opamp := opampserver.New(st, hub)

	// OpAMP WebSocket server on its own port (agents connect here).
	if err := opamp.Start(":4320"); err != nil {
		log.Fatalf("opamp server start: %v", err)
	}
	log.Println("OpAMP listening on :4320")

	// Gin: REST API + WebSocket events for the UI.
	r := gin.Default()
	r.Use(corsMiddleware())
	api.RegisterRoutes(r, st, opamp, hub)

	// Serve the React SPA from the embedded build output.
	sub, err := fs.Sub(uiFS, "ui/dist")
	if err != nil {
		log.Fatalf("embed sub: %v", err)
	}
	r.NoRoute(gin.WrapH(http.FileServer(http.FS(sub))))

	log.Println("API + UI listening on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("gin: %v", err)
	}
}

// corsMiddleware allows the Vite dev server (port 5173) to reach the API.
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, PUT, POST, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
