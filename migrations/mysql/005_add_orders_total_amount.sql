-- Adds the order total in minor currency units. Existing orders retain zero because
-- their original product price snapshot cannot be reconstructed safely.
ALTER TABLE orders
    ADD COLUMN total_amount BIGINT NOT NULL DEFAULT 0 AFTER product_id;
