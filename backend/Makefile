-include .env

.ONESHELL:
.SHELLFLAGS = -ec
OS := $(shell uname)

# 参数变量
ENV ?= "dev"
TEMPLATE_VERSION = 1.8.1
IMAGE_REGISTRY ?= 

# 基础变量
ARTIFACTS_DIR = $(shell pwd)/artifacts
GIT_COMMIT_SHORT_SHA ?= $(shell git rev-parse --short HEAD)
VERSION = $(shell echo "$(ENV)")
APPS = $(shell ls app)
APP_MODEL = $(addsuffix -model, $(APPS))
APP_MODELS = $(addsuffix -models, $(APPS))
APP_DEVS = $(addsuffix -dev, $(APPS))
APP_IMAGES = $(addsuffix -image, $(APPS))
APP_IMAGE = $(shell echo "$(IMAGE_REGISTRY):$(subst -deploy,,$(subst -image,,$(@)))-$(VERSION)")
APIS = $(addsuffix -api, $(APPS))
API_DOCS = $(addsuffix -doc, $(APIS))
RPCS = $(addsuffix -rpc, $(shell ls interface/proto | grep .proto | sed 's/\.proto//'))
PUSH_DEV_APPS = $(addprefix push-dev-, $(APPS))

# 工具变量
GOCTL_PATH = $(shell which goctl)
SSH_PROXY_CMD ?=

# default
.PHONY: default
default:
	@echo "app list:"
	@echo ${APPS}
	@echo "protobuf list:"
	@echo ${PROTOS}

# tidy
.PHONY: tidy
tidy:
	@go mod tidy

# 生成 Gorm Query 和 Model (多数据库配置)
.PHONY: models
models:
	@echo "Gen models"
	@go run pkg/modelgen/modelgen.go -p internal -c etc/db.yaml -m 1

# 编译 APP
.PHONY: $(APPS)
$(APPS): tidy
	@echo "Make $@"
	@make -C app/$@ ENV=${ENV} ARTIFACTS_DIR=${ARTIFACTS_DIR} build

# 编译 APP DEV
.PHONY: $(APP_DEVS)
$(APP_DEVS):
	@echo "Make $@"
	@make -C app/$(subst -dev,,$(@)) ENV=${ENV} ARTIFACTS_DIR=${ARTIFACTS_DIR}/dev build-dev

# 编译 APP IMAGE
.PHONY: $(APP_IMAGES)
$(APP_IMAGES):
	@echo "Make $@"
	@docker build --platform=linux/amd64 --build-arg APP=$(subst -image,,$(@)) -t $(APP_IMAGE) -f deploy/build/golang/Dockerfile .
	@docker push $(APP_IMAGE)
	@docker rmi $(APP_IMAGE)


# 根据 Interface 生成 api
.PHONY: $(APIS)
$(APIS):
	@echo "Gen api $@"
	@${GOCTL_PATH} api go --api=app/$(subst -api,,$(@))/$(subst -api,,$(@)).api --dir=app/$(subst -api,,$(@)) --home template/${TEMPLATE_VERSION} ;

# 生成 api 文档
.PHONY: $(API_DOCS)
$(API_DOCS):
	@rm -rf app/$(subst -api-doc,,$(@))/doc/*
	@${GOCTL_PATH} api doc --dir=app/$(subst -api-doc,,$(@)) --o=app/$(subst -api-doc,,$(@))/doc ;

# 根据 Interface 生成 rpc
.PHONY: $(RPCS)
$(RPCS):
	@echo "Gen rpc $@"
	@${GOCTL_PATH} rpc protoc interface/proto/$(subst -rpc,,$(@)).proto --go_out=interface/pb/golang --go-grpc_out=interface/pb/golang --zrpc_out=app/$(subst -rpc,,$(@)) --home template/${TEMPLATE_VERSION} --client=true;

# 生成 gorm models (单数据库配置)
.PHONY: $(APP_MODEL)
$(APP_MODEL):
	@go run pkg/modelgen/modelgen.go -p app/$(subst -model,,$(@)) -c etc/$(subst -model,,$(@)).yaml

# 生成 gorm models (多数据库配置)
.PHONY: $(APP_MODELS)
$(APP_MODELS):
	@go run pkg/modelgen/modelgen.go -p app/$(subst -models,,$(@)) -c etc/$(subst -models,,$(@)).yaml -m 1


# 编译所有 APP
.PHONY: all
all: 
	@echo "Make all apps"
	@make $(APPS)

.PHONY: all-dev
all-dev: 
	@echo "Make all apps-dev"
	@make $(APP_DEVS)
	