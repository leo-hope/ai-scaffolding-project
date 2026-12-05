ALTER TABLE orders
    ADD COLUMN product_id VARCHAR(36) NULL AFTER user_id;

CREATE INDEX idx_orders_product_id ON orders (product_id);
