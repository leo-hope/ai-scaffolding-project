# 应用日志

服务在 `config.InitConfig` 后初始化日志。`APP_ENV=local` 时，标准库 `log` 同时输出到控制台和滚动文件；其他环境只输出到文件。

默认文件为 `log/ai-scaffolding-project.log`。目录不存在时会自动创建。可通过以下环境变量调整：`LOG_FILE`、`LOG_MAX_SIZE_MB`、`LOG_MAX_BACKUPS`、`LOG_MAX_AGE_DAYS`、`LOG_COMPRESS`。

文件日志由 `lumberjack` 按大小轮转，默认单文件最大 100 MB、保留 10 个备份 30 天，并压缩旧文件。业务代码可继续使用标准库 `log.Printf`，或使用 `applog.Default()` 获取 `Info`/`Error` 接口。
