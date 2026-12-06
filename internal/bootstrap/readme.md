# Bootstrap 使用说明

`bootstrap` 是应用的组合根（composition root）：它只负责打开基础设施、执行可选迁移，并将仓储、应用服务和 HTTP 控制器组装为可运行的 `http.Handler`。业务模块不应要求 `cmd/main.go` 随功能增长而持续修改。

## 启动流程

`bootstrap.New(ctx, database)` 的执行顺序如下：

1. 使用 `dal.OpenMySQL` 打开 MySQL 连接；`MYSQL_DSN` 必须有效。
2. 当 `DatabaseConfig.AutoMigrate` 为 `true` 时，依次调用已注册模块的 `Migrate`。
3. 调用 `NewHandler` 创建 Gin 路由，并将数据库关闭函数封装在 `Application.Close`。

`cmd/main.go` 应在退出时调用 `Application.Close()`。本地环境默认开启自动迁移；生产环境应通过 `DB_AUTO_MIGRATE=false` 关闭它，并使用 `migrations/mysql/` 中的受控脚本变更表结构。

## 添加业务模块

每个模块实现 `module` 接口：

```go
type module interface {
    Migrate(*gorm.DB) error
    Routes(*gorm.DB) controller.RouteRegistrar
}
```

在 `internal/bootstrap/` 中创建模块类型：`Migrate` 调用该模块的仓储迁移，`Routes` 创建 repository、application service 和 controller，并返回 controller 的路由注册器。最后将模块加入 `module.go` 的 `modules()` 列表。列表顺序同时决定自动迁移顺序；存在表依赖时先注册被依赖模块。

不要把具体 repository、service 或 controller 装配逻辑重新放回 `cmd/main.go` 或 `NewHandler`。

## 测试

`NewHandler` 接受已有的 `*gorm.DB`，因此可独立验证路由注册而无需打开真实数据库。运行：

```bash
go test ./internal/bootstrap
go test ./...
```
