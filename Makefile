.PHONY: help generate-flags check-openfeature-cli start-frontend start-backend start-go-feature-flag dev

.DEFAULT_GOAL := help

help:
	@echo "Usage: make <target>"
	@echo ""
	@echo "Dev:"
	@echo "  dev                    Start all services (instructions)"
	@echo "  start-go-feature-flag  Start go-feature-flag relay proxy (Docker, port 1031)"
	@echo "  start-backend          Start Go API backend (port 8080)"
	@echo "  start-frontend         Start Next.js frontend (port 3000)"
	@echo ""
	@echo "Other:"
	@echo "  generate-flags         Generate OpenFeature React/Node hooks"
	@echo "  run-load-gen           Run k6 load test (25 VUs, 30m)"

generate-flags: check-openfeature-cli
	openfeature generate react
	openfeature generate nodejs
	@echo "Flags generated."

check-openfeature-cli:
	@if ! command -v openfeature >/dev/null 2>&1; then \
		echo "Error: OpenFeature CLI not available"; \
		echo "Please install OpenFeature CLI: https://github.com/open-feature/cli#installation"; \
		exit 1; \
	fi

run-load-gen:
	docker run --network="host" --rm -i grafana/k6 run --vus 25 --duration 30m - <k6/products.js

start-go-feature-flag:
	docker run --rm -p 1031:1031 \
	  -v $(PWD)/go-feature-flag/relay-proxy-config.yaml:/goff/goff-proxy.yaml \
	  -v $(PWD)/go-feature-flag/flags.goff.yaml:/goff/flags.goff.yaml \
	  gofeatureflag/go-feature-flag:latest

start-backend:
	cd backend-go && go run ./main.go

start-frontend:
	cd frontend-next && npm run dev

dev:
	@echo "Start each service in a separate terminal:"
	@echo "  make start-go-feature-flag"
	@echo "  make start-backend"
	@echo "  make start-frontend"