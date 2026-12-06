# AI Scaffolding Project

一个面向 Go 微服务的分层脚手架。

## 开始使用

1. 将 `go.mod` 中的模块名替换为实际仓库地址。
2. 调整 `config/config.go` 的静态配置加载方式，并接入 Nacos 动态配置。
3. 在 `api/proto` 中定义对外 gRPC 接口，生成代码后由 `internal/adapter/grpc` 实现。
4. 按业务域在 `internal/application`、`internal/domain`、`internal/infra` 中增加模块。

```bash
go run ./cmd
go test ./...
```

启动后可访问 `GET /healthz`，或调用 `POST /v1/orders`。详见 [HTTP API](docs/http-api.md)。

首次本地运行前，执行 `./scripts/setup-local-mysql.sh` 创建本地 MySQL 数据库与未追踪的 `.env.local`，然后运行 `go run ./cmd`。

## 分层约定

- `api`：对外提供的 RPC 接口，如gRPC。
- `internal/adapter`：HTTP、gRPC、Dubbo、Pulsar、Job 等输入适配器。
- `internal/application`：应用层和业务编排层。
- `internal/domain`：领域实体、值对象和领域服务。
- `internal/infra`：仓库、缓存与其他基础设施实现。
- `internal/integration`：外部服务防腐层。
- `internal/common`：跨模块共享的基础能力；仅在确有通用性时放入。
- `pkg/plugin`：稳定、可供工程外实现的插件契约。

目录中的 `.gitkeep` 是待填充的扩展点，可在加入实际源码后删除。
