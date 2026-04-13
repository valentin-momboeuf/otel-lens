# ── Stage 1 : build the React UI ──────────────────────────────────────────────
FROM node:20-alpine AS ui-builder

WORKDIR /app/ui
COPY ui/package*.json ./
RUN npm ci
COPY ui/ ./
# Output goes to server/ui/dist (configured in vite.config.ts)
RUN npm run build

# ── Stage 2 : build the Go server (with embedded UI) ──────────────────────────
FROM golang:1.22-alpine AS go-builder

WORKDIR /app/server
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
# Copy the freshly-built React assets so the go:embed directive is satisfied.
COPY --from=ui-builder /app/server/ui/dist ./ui/dist
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /opamp-server .

# ── Stage 3 : minimal runtime image ───────────────────────────────────────────
FROM scratch

COPY --from=go-builder /opamp-server /opamp-server
# CA certs for any future HTTPS calls from the server.
COPY --from=go-builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

EXPOSE 8080 4320

ENTRYPOINT ["/opamp-server"]
