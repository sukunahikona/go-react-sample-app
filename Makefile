APP_NAME := go-react-sample-app
IMAGE := $(APP_NAME):dev
PORT := 8080
GO_IMAGE := golang:1.23-alpine

.PHONY: build run stop logs test vet fmt tidy clean

build:
	docker build -t $(IMAGE) .

run: build
	docker run --rm -d --name $(APP_NAME) -p $(PORT):8080 $(IMAGE)
	@echo "server running at http://localhost:$(PORT)"

stop:
	docker stop $(APP_NAME)

logs:
	docker logs -f $(APP_NAME)

test:
	docker run --rm -v "$(CURDIR)":/src -w /src $(GO_IMAGE) go test ./...

vet:
	docker run --rm -v "$(CURDIR)":/src -w /src $(GO_IMAGE) go vet ./...

fmt:
	docker run --rm -v "$(CURDIR)":/src -w /src $(GO_IMAGE) go fmt ./...

tidy:
	docker run --rm -v "$(CURDIR)":/src -w /src $(GO_IMAGE) go mod tidy

clean:
	-docker rm -f $(APP_NAME)
	-docker rmi $(IMAGE)
