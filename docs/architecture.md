# 架构说明

调用方向建议为：`adapter → application → domain`，基础设施与外部集成由 `infra` 和 `integration` 提供实现。领域层不依赖传输协议、数据库或第三方 SDK。

| 目录            | 职责 |
|---------------| --- |
| `adapter`     | 协议入口与请求/响应组装 |
| `application` | 用例编排、事务边界 |
| `domain`      | 领域规则与模型 |
| `infra`       | 持久化、缓存等技术实现 |
| `integration` | 外部服务防腐层 |
