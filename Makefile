IMAGE ?= opamp-manager
TAG   ?= latest

.PHONY: build-ui build-server build docker-build helm-install dev

## Build the React UI into server/ui/dist
build-ui:
	cd ui && npm ci && npm run build

## Build the Go binary (requires build-ui to have run first)
build-server:
	cd server && go build -o ../bin/opamp-server .

## Build both
build: build-ui build-server

## Build the Docker image (multi-stage, includes build-ui + build-server)
docker-build:
	docker build -t $(IMAGE):$(TAG) .

## Deploy / upgrade on the current Kubernetes context
helm-install:
	helm upgrade --install opamp-manager helm/opamp-manager/ \
	  --set image.repository=$(IMAGE) \
	  --set image.tag=$(TAG)

## Run Go server + Vite dev server side by side (requires tmux or two terminals)
dev:
	@echo "Starting Go server on :8080 and :4320"
	@echo "Starting Vite dev server on :5173"
	@trap 'kill 0' INT; \
	  (cd server && go run .) & \
	  (cd ui && npm run dev) & \
	  wait
