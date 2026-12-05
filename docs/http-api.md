# HTTP API

The service starts a Gin server on `:8080` by default. Override the listen address with `HTTP_ADDR`, for example `HTTP_ADDR=:8081 go run ./cmd`. It requires `MYSQL_DSN`; for local development, run `./scripts/setup-local-mysql.sh` once to generate `.env.local`.

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/healthz` | Liveness endpoint; responds with `{"status":"ok"}`. |
| `POST` | `/v1/orders` | Creates the module-A order example. |
| `GET` | `/v1/orders` | Lists orders with bounded offset pagination. |
| `GET` | `/v1/orders/:id` | Reads a persisted module-A order. |
| `PUT` | `/v1/orders/:id` | Updates the order's `userId`. |

Create an order:

```bash
curl -X POST http://localhost:8080/v1/orders \
  -H 'Content-Type: application/json' \
  -d '{"userId":"user-123"}'
```

The response is `201 Created` with `id`, `userId`, and `status` fields. Route registration belongs in `internal/adapter/controller/gin_router.go`; keep its handlers thin and delegate business work to `internal/application`.

Read the created order:

```bash
curl http://localhost:8080/v1/orders/<id>
```

Update the associated user of an order:

```bash
curl -X PUT http://localhost:8080/v1/orders/<id> \
  -H 'Content-Type: application/json' \
  -d '{"userId":"user-456"}'
```

List orders. `page` defaults to `1` and may not exceed `1000`; `pageSize` defaults to `10` and may not exceed `50`. Results are ordered by newest creation time first, with ID as a deterministic tie-breaker.

```bash
curl 'http://localhost:8080/v1/orders?page=1&pageSize=10'
```

The response includes `items`, `total`, `page`, `pageSize`, and `totalPages`. Invalid page values return `400 Bad Request` with an `error` message.

Run the MySQL-backed integration test after the local setup script:

```bash
source .env.local
go test -tags=integration ./...
```
