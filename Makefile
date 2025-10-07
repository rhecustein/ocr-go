APP_NAME := kfd-ocr
BUILD_DIR := build
BINARY_PATH := $(BUILD_DIR)/$(APP_NAME)
GOOS ?= linux
GOARCH ?= amd64

build: vendor
	@echo "Building $(APP_NAME)"
	@if [ -d "$(BUILD_DIR)" ]; then rm -rf $(BUILD_DIR); fi
	@mkdir -p $(BUILD_DIR)
	@CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) GOFLAGS=-mod=vendor \
	  go build -a -installsuffix cgo -o $(BINARY_PATH) ./cmd/kfd-ocr/ \
		|| { echo "Build failed"; exit 1; }
	@echo "Build location: $(BINARY_PATH)"
	@echo "Done"

run:
	@echo "Running $(APP_NAME)"
	@if [ -f "$(BINARY_PATH)" ]; then \
		chmod +x $(BINARY_PATH); \
		./$(BINARY_PATH); \
	else \
		echo "Error: Binary not found. Run 'make build' first."; \
		exit 1; \
	fi

vendor:
	@echo "Vendoring dependencies"
	@go mod tidy && go mod vendor \
		|| { echo "Vendoring failed"; exit 1; }
	@echo "Dependencies vendored"

config-dockerfile:
	@echo "Creating Dockerfile"
	@if [ -f "Dockerfile" ]; then rm Dockerfile; fi
	@cp Dockerfile.example Dockerfile
	@echo "Dockerfile created"

config-docker:
	@echo "Creating Docker config"
	@if [ ! -f Dockerfile ]; then \
		echo "Dockerfile not found. Run 'make config-dockerfile' first."; \
		exit 1; \
	fi
	@if [ -f "config.docker.yaml" ]; then rm -f config.docker.yaml; fi
	@cp config.example.yaml config.docker.yaml
	@if [ -f "docker-compose.yaml" ]; then rm -f docker-compose.yaml; fi
	@cp docker-compose.example.yaml docker-compose.yaml
	@sh -c '\
		printf "Enter Server host [default: 0.0.0.0]: "; read SERVER_HOST; \
		printf "Enter Server port [default: 40040]: "; read SERVER_PORT; \
		\
		SERVER_HOST=$${SERVER_HOST:-0.0.0.0}; \
		SERVER_PORT=$${SERVER_PORT:-40040}; \
		sed -i "s|host: \"0.0.0.0\"|host: \"$$SERVER_HOST\"|g" config.docker.yaml; \
		sed -i "s|port: 40040|port: $$SERVER_PORT|g" config.docker.yaml; \
		sed -i "s|40040:40040|$$SERVER_PORT:$$SERVER_PORT|g" docker-compose.yaml; \
	'
	@echo "Docker config created"

config-docker-dev:
	@echo "Creating Docker dev config"
	@if [ ! -f Dockerfile ]; then \
		echo "Dockerfile not found. Run 'make config-dockerfile' first."; \
		exit 1; \
	fi
	@if [ -f "config.dev.yaml" ]; then rm -f config.dev.yaml; fi
	@cp config.example.yaml config.dev.yaml
	@if [ -f "docker-compose.dev.yaml" ]; then rm -f docker-compose.dev.yaml; fi
	@cp docker-compose.example.yaml docker-compose.dev.yaml
	@sh -c '\
		printf "Enter Server host [default: 0.0.0.0]: "; read SERVER_HOST; \
		printf "Enter Server port [default: 40040]: "; read SERVER_PORT; \
		\
		SERVER_HOST=$${SERVER_HOST:-0.0.0.0}; \
		SERVER_PORT=$${SERVER_PORT:-40040}; \
		sed -i "s|host: \"0.0.0.0\"|host: \"$$SERVER_HOST\"|g" config.dev.yaml; \
		sed -i "s|port: 40040|port: $$SERVER_PORT|g" config.dev.yaml; \
		sed -i "s|kfd-ocr|dev|g" docker-compose.dev.yaml; \
		sed -i "s|config.docker.yaml|config.dev.yaml|g" docker-compose.dev.yaml; \
		sed -i "s|40040:40040|$$SERVER_PORT:$$SERVER_PORT|g" docker-compose.dev.yaml; \
	'
	@echo "Docker dev config created"

test:
	@echo "Running tests"
	@go test ./internal/services/ocr/bank/monthly/... \
		|| { echo "Tests failed"; exit 1; }
	@echo "Tests passed"

.PHONY: build vendor config-docker config-docker-dev test
