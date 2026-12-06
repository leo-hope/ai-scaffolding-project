-- Stores immutable product snapshots for each order line.
CREATE TABLE order_items (
    id BIGINT NOT NULL AUTO_INCREMENT,
    order_id VARCHAR(36) NOT NULL,
    product_id VARCHAR(36) NOT NULL,
    title VARCHAR(255) NOT NULL,
    shop_id VARCHAR(36) NOT NULL,
    unit_price BIGINT NOT NULL,
    quantity BIGINT UNSIGNED NOT NULL,
    total_amount BIGINT NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    INDEX idx_order_items_order_id (order_id),
    INDEX idx_order_items_product_id (product_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Backfill historical single-product orders as one line item.
INSERT INTO order_items (
    order_id, product_id, title, shop_id, unit_price, quantity, total_amount, created_at, updated_at
)
SELECT
    id, product_id, title, shop_id, total_amount, 1, total_amount, created_at, updated_at
FROM orders
WHERE product_id IS NOT NULL AND product_id <> '';
