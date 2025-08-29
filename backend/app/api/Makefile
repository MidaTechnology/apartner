ENV ?= "dev"
ARTIFACTS_DIR ?= "."
IMAGE_REGISTRY ?=

# build
.PHONY: build
build:
	@echo "Build api"
	@CGO_ENABLED=0 go build -o ${ARTIFACTS_DIR}/api api.go

.PHONY: build-dev
build-dev:
	@echo "Build api dev"
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ${ARTIFACTS_DIR}/api api.go