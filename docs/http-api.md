# HTTP API

The service starts a Gin server on `:8080` by default. Override the listen address with `HTTP_ADDR`, for example `HTTP_ADDR=:8081 go run ./cmd`. It requires `MYSQL_DSN`; for local development, run `./scripts/setup-local-mysql.sh` once to generate `.env.local`.

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/healthz` | Liveness endpoint; responds with `{"status":"ok"}`. |
| `POST` | `/v1/orders` | Creates the module-A order example. |
| `GET` | `/v1/orders` | Lists orders with bounded offset pagination. |
| `GET` | `/v1/orders/:id` | Reads a persisted module-A order. |
| `PUT` | `/v1/orders/:id` | Replaces the order's user and item lines. |
| `POST` | `/v1/products` | Creates a product. |
| `GET` | `/v1/products` | Lists products with bounded offset pagination. |
| `GET` | `/v1/products/:id` | Reads a product. |
| `PUT` | `/v1/products/:id` | Replaces a product's name, price, and status. |
| `DELETE` | `/v1/products/:id` | Disables a product. |

Create an order:

```bash
curl -X POST http://localhost:8080/v1/orders \
  -H 'Content-Type: application/json' \
  -d '{"userId":"user-123","items":[{"productId":"<enabled-product-id>","quantity":2}]}'
```

Order responses include `items`; each line contains its generated numeric `id` plus immutable product, title, shop, unit-price, quantity, and line-total snapshots. `totalAmount` is the sum of all line totals in minor currency units (for example, cents). Root `title` and `shopId` are retained for compatibility and come from the first line item. Responses also include `createdAt` and `updatedAt`, encoded as RFC 3339 timestamps with fractional seconds when present. Keep handlers thin and delegate business work to `internal/application`.

Read the created order:

```bash
curl http://localhost:8080/v1/orders/<id>
```

Replace an order's user and item lines:

```bash
curl -X PUT http://localhost:8080/v1/orders/<id> \
  -H 'Content-Type: application/json' \
  -d '{"userId":"user-456","items":[{"productId":"<enabled-product-id>","quantity":3}]}'
```

List orders. `page` defaults to `1` and may not exceed `1000`; `pageSize` defaults to `10` and may not exceed `50`. Results are ordered by newest creation time first, with ID as a deterministic tie-breaker.

```bash
curl 'http://localhost:8080/v1/orders?page=1&pageSize=10'
```

The response includes `items`, `total`, `page`, `pageSize`, and `totalPages`. Invalid page values return `400 Bad Request` with an `error` message.

Create a product. `shopId` is required and immutable after creation. `price` is an integer in minor currency units; products default to `enabled` when status is omitted.

```bash
curl -X POST http://localhost:8080/v1/products \
  -H 'Content-Type: application/json' \
  -d '{"shopId":"shop-123","name":"Starter plan","price":9900}'
```

List products with the same page limits as orders:

```bash
curl 'http://localhost:8080/v1/products?page=1&pageSize=10'
```

`PUT /v1/products/:id` requires `name`, `price`, and `status` (`enabled` or `disabled`). `DELETE /v1/products/:id` marks the product disabled; it preserves historical order references and disabled products cannot be used for new or modified orders.

For databases where `orders.product_id` was created as `TEXT` or `LONGTEXT`, run [003_fix_orders_product_id_type.sql](../migrations/mysql/003_fix_orders_product_id_type.sql) before creating the product ID index. It converts the column to `VARCHAR(36)` and creates the index only when absent.

Run [004_add_orders_products_updated_at.sql](../migrations/mysql/004_add_orders_products_updated_at.sql) once on existing databases to add `updated_at`. The MySQL column refreshes itself on every SQL update; GORM also maintains it for service writes.

Run [005_add_orders_total_amount.sql](../migrations/mysql/005_add_orders_total_amount.sql) once on existing databases to add the order amount snapshot. Existing orders are initialized to `0` because their historical product price cannot be reconstructed safely.

Run [006_add_product_shop_and_order_snapshot.sql](../migrations/mysql/006_add_product_shop_and_order_snapshot.sql) once on existing databases. It initializes historical `shop_id` and order `title` values to empty strings; backfill them from business data before using those products to create new orders.

Run [007_create_order_items.sql](../migrations/mysql/007_create_order_items.sql) after the earlier order migrations. It creates `order_items` and backfills each historical order with one quantity-one line using its existing product snapshot. The legacy `orders.product_id` column remains for migration compatibility; new writes use `order_items` as the product source of truth.

Run the MySQL-backed integration test after the local setup script:

```bash
source .env.local
go test -tags=integration ./...
```
