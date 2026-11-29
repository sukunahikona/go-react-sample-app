APP_NAME := go-react-sample-app
PORT := 8080
GO_IMAGE := golang:1.23-alpine
COMPOSE := docker compose -f infra/docker-compose.yml

.PHONY: build up down logs test vet fmt tidy wire clean

build:
	$(COMPOSE) build

up: build
	$(COMPOSE) up -d
	@echo "api running at http://localhost:$(PORT)"
	@echo "web running at http://localhost:3000"

down:
	$(COMPOSE) down

logs:
	$(COMPOSE) logs -f

test:
	docker run --rm -v "$(CURDIR)/backend":/src -w /src $(GO_IMAGE) go test ./...

vet:
	docker run --rm -v "$(CURDIR)/backend":/src -w /src $(GO_IMAGE) go vet ./...

fmt:
	docker run --rm -v "$(CURDIR)/backend":/src -w /src $(GO_IMAGE) go fmt ./...

tidy:
	docker run --rm -v "$(CURDIR)/backend":/src -w /src $(GO_IMAGE) go mod tidy

wire:
	docker run --rm -v "$(CURDIR)/backend":/src -w /src $(GO_IMAGE) go run github.com/google/wire/cmd/wire@v0.6.0 ./...

clean:
	$(COMPOSE) down -v
