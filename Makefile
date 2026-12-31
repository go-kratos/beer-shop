SHELL := /bin/sh

GO ?= go
NPM ?= npm
COMPOSE ?= docker compose
BUF ?= buf
BUF_VERSION ?= v1.76.0

.DEFAULT_GOAL := help

.PHONY: help init generate test test-api test-web build build-api build-web run
.PHONY: docker-build docker-up docker-down docker-logs docker-ps docker-config

help: ## 显示可用目标
	@printf '%s\n' \
		'make init           安装固定版本的 Buf 代码生成工具' \
		'make generate       生成 Go 代码' \
		'make test           运行后端和前端测试' \
		'make build          构建后端二进制和前端静态文件' \
		'make run            在本机启动 API' \
		'make docker-up      构建并通过 Compose 启动完整服务' \
		'make docker-down    停止服务（保留数据卷）' \
		'make docker-logs    跟踪服务日志' \
		'make docker-config  校验并渲染 Compose 配置'

init: ## 安装固定版本的 Buf；Wire 由主模块 go generate 运行
	$(GO) install github.com/bufbuild/buf/cmd/buf@$(BUF_VERSION)

generate: ## 生成 Protobuf、HTTP/gRPC、OpenAPI 和 Wire 代码
	$(BUF) generate
	$(BUF) generate --template buf.gen.conf.yaml
	$(GO) generate ./cmd/server

test: test-api test-web ## 运行全部测试

test-api:
	$(GO) test ./...
	$(GO) vet ./...

test-web:
	$(NPM) --prefix web ci
	$(NPM) --prefix web test -- --run
	$(NPM) --prefix web run typecheck

build: build-api build-web ## 构建全部应用

build-api:
	mkdir -p bin
	CGO_ENABLED=0 $(GO) build -trimpath -o bin/server ./cmd/server

build-web:
	$(NPM) --prefix web ci
	$(NPM) --prefix web run build

run: ## 在本机运行 API（需自行准备 PostgreSQL/Redis）
	$(GO) run ./cmd/server -conf configs

docker-build: ## 构建 API 和 Web 镜像
	$(COMPOSE) build

docker-up: ## 一键构建并启动完整服务
	$(COMPOSE) up --build -d
	$(COMPOSE) ps

docker-down: ## 停止并删除容器和默认网络，保留命名卷
	$(COMPOSE) down

docker-logs: ## 跟踪全部服务日志
	$(COMPOSE) logs --tail=200 -f

docker-ps: ## 查看服务与健康状态
	$(COMPOSE) ps

docker-config: ## 校验 Compose 文件并输出最终配置
	$(COMPOSE) config
