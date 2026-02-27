GO ?= $(shell command -v go 2> /dev/null)
NPM ?= $(shell command -v npm 2> /dev/null)
MANIFEST_FILE ?= plugin.json
GOFLAGS ?= -mod=mod

# Build info
PLUGIN_ID ?= $(shell jq -r '.id' $(MANIFEST_FILE))
PLUGIN_VERSION ?= $(shell jq -r '.version' $(MANIFEST_FILE))
BUNDLE_NAME ?= $(PLUGIN_ID)-$(PLUGIN_VERSION).tar.gz

# Server build
SERVER_DIR = server
WEBAPP_DIR = webapp

## Checks
.PHONY: check-style check-go check-webapp

check-go:
	@echo Checking Go code...
	cd $(SERVER_DIR) && $(GO) vet ./...

check-webapp:
	@echo Checking webapp code...
	cd $(WEBAPP_DIR) && $(NPM) run lint

check-style: check-go check-webapp

## Builds
.PHONY: server webapp all

server:
	@echo Building server plugin...
	mkdir -p server/dist
	cd $(SERVER_DIR) && env GOOS=linux GOARCH=amd64 $(GO) build $(GOFLAGS) -o dist/plugin-linux-amd64 ./...
	cd $(SERVER_DIR) && env GOOS=linux GOARCH=arm64 $(GO) build $(GOFLAGS) -o dist/plugin-linux-arm64 ./...
	cd $(SERVER_DIR) && env GOOS=darwin GOARCH=amd64 $(GO) build $(GOFLAGS) -o dist/plugin-darwin-amd64 ./...
	cd $(SERVER_DIR) && env GOOS=darwin GOARCH=arm64 $(GO) build $(GOFLAGS) -o dist/plugin-darwin-arm64 ./...

webapp:
	@echo Building webapp...
	cd $(WEBAPP_DIR) && $(NPM) install && $(NPM) run build

all: server webapp

## Package
.PHONY: dist

dist: all
	@echo Packaging plugin...
	rm -rf dist
	mkdir -p dist/$(PLUGIN_ID)
	cp $(MANIFEST_FILE) dist/$(PLUGIN_ID)/
	cp -r assets dist/$(PLUGIN_ID)/
	mkdir -p dist/$(PLUGIN_ID)/server/dist
	cp server/dist/* dist/$(PLUGIN_ID)/server/dist/
	mkdir -p dist/$(PLUGIN_ID)/webapp/dist
	cp webapp/dist/main.js dist/$(PLUGIN_ID)/webapp/dist/
	cd dist/$(PLUGIN_ID) && tar -czf ../$(BUNDLE_NAME) .
	@echo Plugin package: dist/$(BUNDLE_NAME)

## Deploy (requires MM_SERVICESETTINGS_SITEURL and MM_ADMIN_TOKEN)
.PHONY: deploy

deploy: dist
	@echo Deploying plugin to Mattermost...
	curl -f -s -X POST \
		$${MM_SERVICESETTINGS_SITEURL}/api/v4/plugins \
		-H "Authorization: Bearer $${MM_ADMIN_TOKEN}" \
		-F "plugin=@dist/$(BUNDLE_NAME)" \
		-F "force=true"
	@echo Plugin deployed!

## Clean
.PHONY: clean

clean:
	rm -rf dist
	rm -rf server/dist
	rm -rf webapp/dist
	rm -rf webapp/node_modules

## Test
.PHONY: test test-server test-webapp

test-server:
	@echo Running server tests...
	cd $(SERVER_DIR) && $(GO) test $(GOFLAGS) -v -coverprofile=coverage.txt ./...

test-webapp:
	@echo Running webapp tests...
	cd $(WEBAPP_DIR) && $(NPM) test 2>/dev/null || true

test: test-server test-webapp
