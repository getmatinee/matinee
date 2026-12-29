# Copyright (C) 2024-2026 Swissmakers GmbH
# Author: Michael André Reber
# License: AGPL-3.0-or-later
# https://github.com/getmatinee/matinee
#
# Developer entry points for the workspace. Set ENGINE=docker COMPOSE="docker compose" to use Docker instead of Podman

.PHONY: check-local check-release help ffmpeg build up up-build down logs clean lint test dev-server dev-web dev-build dev-up dev-up-postgres dev-down dev-logs dev-data-dirs

ENGINE ?= podman
COMPOSE ?= $(ENGINE) compose
DATABASE_URL ?= sqlite://$(CURDIR)/matinee-server/matinee-dev.db
# The container default /data is unavailable when running from source
DEV_DATA ?= $(CURDIR)/matinee-server/dev-data
COMPOSE_DEV = $(COMPOSE) -f docker-compose.dev.yml
COMPOSE_QUICK = $(COMPOSE) -f matinee-container/docker-compose.yml
COMPOSE_BUILD = $(COMPOSE_QUICK) -f matinee-container/docker-compose.build.yml
# Path of a Go tool on PATH or in the Go bin directory, empty when it is not installed
GO_TOOL = $$(command -v $(1) 2>/dev/null || { gobin="$$(go env GOBIN)"; [ -n "$$gobin" ] || gobin="$$(go env GOPATH)/bin"; [ -x "$$gobin/$(1)" ] && echo "$$gobin/$(1)"; })

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

ffmpeg: ## Build a local FFmpeg image variant (use via FFMPEG_IMAGE=localhost/matinee-ffmpeg:local)
	$(ENGINE) build -t matinee-ffmpeg:local -f matinee-ffmpeg/Containerfile matinee-ffmpeg

build: ## Build the server and web images from matinee-server and matinee-web (FFmpeg is pulled from Docker Hub by default)
	$(COMPOSE_BUILD) build

up: ## Start all services from the published images
	$(COMPOSE_QUICK) up -d

up-build: ## Start all services from the images make build produced
	$(COMPOSE_BUILD) up -d

down: ## Stop all services
	$(COMPOSE_QUICK) down

logs: ## Show logs from all services
	$(COMPOSE_QUICK) logs -f

clean: ## Remove all containers and volumes
	$(COMPOSE_QUICK) down -v

lint: ## Run source checks, ESLint and the backend gates
	node matinee-web/scripts/check-comments.mjs matinee-server matinee-web matinee-translations matinee-container matinee-ffmpeg scripts Makefile .env.example .editorconfig docker-compose.dev.yml .gitea .github _dev/scripts _dev/matinee-tv _dev/matinee-mobile _dev/matinee-clients _dev/matinee-rpm _dev/matinee-deb _dev/matinee-win
	@if [ -d _dev/matinee-plugins ]; then node matinee-web/scripts/check-comments.mjs _dev/matinee-plugins; fi
	node matinee-translations/scripts/check-locales.mjs
	node matinee-web/scripts/sync-locales.mjs --check
	node matinee-web/scripts/check-ui.mjs
	cd matinee-web && npm exec -- eslint .
	cd matinee-server && go build ./... && go vet ./... && GOOS=windows go vet ./... && test -z "$$(gofmt -l internal/ cmd/)"
	@cd matinee-server && \
	linter="$(call GO_TOOL,golangci-lint)"; \
	if [ -n "$$linter" ]; then \
		"$$linter" run ./...; \
	else \
		echo 'golangci-lint is not installed, skipping. Install it with:'; \
		echo '  go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest'; \
	fi
	@cd matinee-server && \
	finder="$(call GO_TOOL,deadcode)"; \
	if [ -n "$$finder" ]; then \
		report="$$("$$finder" ./...)" || { echo "$$report"; echo 'deadcode could not run'; exit 1; }; \
		found="$$(printf '%s\n' "$$report" | grep -v '/dbtest/' || true)"; \
		if [ -n "$$found" ]; then echo "$$found"; echo 'unreachable code, remove it or give it a caller'; exit 1; fi; \
	else \
		echo 'deadcode is not installed, skipping. Install it with:'; \
		echo '  go install golang.org/x/tools/cmd/deadcode@latest'; \
	fi
	@for app in matinee-web _dev/matinee-tv _dev/matinee-clients; do \
		[ -d "$$app" ] || continue; \
		if [ -x "$$app/node_modules/.bin/knip" ]; then \
			(cd "$$app" && npm run lint:dead) || exit 1; \
		else \
			echo "knip is not installed in $$app, skipping. Install it with:"; \
			echo "  cd $$app && npm install"; \
		fi; \
	done

check-local: ## Verify working files, versions, translations and plugin manifests without Git
	node scripts/check-release.mjs --local

check-release: ## Also compare the working files with the Git revisions selected by release builds
	node scripts/check-release.mjs

test: ## Run the backend, web, TV, phone, plugin and packaging test suites
	if [ -d matinee-server ]; then \
		cd matinee-server && go test ./...; \
	fi
	if [ -d matinee-translations ]; then \
		cd matinee-translations && npm test; \
	fi
	if [ -d matinee-web ]; then \
		cd matinee-web && npm run typecheck && npm test; \
	fi
	if [ -d _dev/matinee-tv ]; then \
		cd _dev/matinee-tv && npm run typecheck && npm test; \
	fi
	if [ -d _dev/matinee-clients ]; then \
		cd _dev/matinee-clients && npm run typecheck && npm test; \
	fi
	if [ -d _dev/matinee-plugins ]; then \
		python3 _dev/matinee-plugins/scripts/validate.py && \
		node --test _dev/matinee-plugins/plugins/*/*.test.js; \
	fi
	node --test scripts/*.test.mjs
	@if [ -f _dev/scripts/fetch-demo-library.test.py ]; then python3 _dev/scripts/fetch-demo-library.test.py; fi

dev-server: ## Run the backend from source
	cd matinee-server && DATABASE_URL=$(DATABASE_URL) \
		BRANDING_PATH=$(DEV_DATA)/branding \
		PLUGINS_PATH=$(DEV_DATA)/plugins \
		METADATA_CACHE_PATH=$(DEV_DATA)/metadata-cache \
		go run cmd/server/main.go

dev-web: ## Run the web interface from source
	cd matinee-web && npm run dev

dev-data-dirs: ## Create /opt/matinee-data bind-mount directories
	sudo mkdir -p /opt/matinee-data/db /opt/matinee-data/postgres /opt/matinee-data/hls /opt/matinee-data/metadata /opt/matinee-data/branding /opt/matinee-data/media /opt/matinee-data/plugins /opt/matinee-data/cuda-cache
	sudo chown -R $$(id -u):$$(id -g) /opt/matinee-data

dev-build: ## Build dev images (bind mounts under /opt/matinee-data)
	$(COMPOSE_DEV) build

dev-up: ## Start dev stack (bind mounts under /opt/matinee-data)
	$(COMPOSE_DEV) up -d

dev-up-postgres: ## Start dev stack plus the optional PostgreSQL service
	$(COMPOSE_DEV) --profile postgres up -d

dev-down: ## Stop dev stack
	$(COMPOSE_DEV) --profile postgres down

dev-logs: ## Follow dev stack logs
	$(COMPOSE_DEV) logs -f
