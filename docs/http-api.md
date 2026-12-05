# HTTP API

The service starts a Gin server on `:8080` by default. Override the listen address with `HTTP_ADDR`, for example `HTTP_ADDR=:8081 go run ./cmd`. It requires `MYSQL_DSN`; for local development, run `./scripts/setup-local-mysql.sh` once to generate `.env.local`.

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/healthz` | Liveness endpoint; responds with `{"status":"ok"}`. |
| `POST` | `/v1/orders` | Creates the module-A order example. |
| `GET` | `/v1/orders` | Lists orders with bounded offset pagination. |
| `GET` | `/v1/orders/:id` | Reads a persisted module-A order. |
| `PUT` | `/v1/orders/:id` | Updates the order's `userId` and `productId`. |
| `POST` | `/v1/products` | Creates a product. |
| `GET` | `/v1/products` | Lists products with bounded offset pagination. |
| `GET` | `/v1/products/:id` | Reads a product. |
| `PUT` | `/v1/products/:id` | Replaces a product's name, price, and status. |
| `DELETE` | `/v1/products/:id` | Disables a product. |

Create an order:

```bash
curl -X POST http://localhost:8080/v1/orders \
  -H 'Content-Type: application/json' \
  -d '{"userId":"user-123","productId":"<enabled-product-id>"}'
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
  -d '{"userId":"user-456","productId":"<enabled-product-id>"}'
```

List orders. `page` defaults to `1` and may not exceed `1000`; `pageSize` defaults to `10` and may not exceed `50`. Results are ordered by newest creation time first, with ID as a deterministic tie-breaker.

```bash
curl 'http://localhost:8080/v1/orders?page=1&pageSize=10'
```

The response includes `items`, `total`, `page`, `pageSize`, and `totalPages`. Invalid page values return `400 Bad Request` with an `error` message.

Create a product. `price` is an integer in minor currency units; products default to `enabled` when status is omitted.

```bash
curl -X POST http://localhost:8080/v1/products \
  -H 'Content-Type: application/json' \
  -d '{"name":"Starter plan","price":9900}'
```

List products with the same page limits as orders:

```bash
curl 'http://localhost:8080/v1/products?page=1&pageSize=10'
```

`PUT /v1/products/:id` requires `name`, `price`, and `status` (`enabled` or `disabled`). `DELETE /v1/products/:id` marks the product disabled; it preserves historical order references and disabled products cannot be used for new or modified orders.

For databases where `orders.product_id` was created as `TEXT` or `LONGTEXT`, run [003_fix_orders_product_id_type.sql](../migrations/mysql/003_fix_orders_product_id_type.sql) before creating the product ID index. It converts the column to `VARCHAR(36)` and creates the index only when absent.

Run the MySQL-backed integration test after the local setup script:

```bash
source .env.local
go test -tags=integration ./...
```
