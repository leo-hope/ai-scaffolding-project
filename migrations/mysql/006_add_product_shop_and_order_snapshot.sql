-- Adds product ownership and immutable product snapshots to orders.
-- Historical rows require an application-specific backfill after this migration.
ALTER TABLE products
    ADD COLUMN shop_id VARCHAR(36) NOT NULL DEFAULT '' AFTER id;

ALTER TABLE orders
    ADD COLUMN title VARCHAR(255) NOT NULL DEFAULT '' AFTER product_id,
    ADD COLUMN shop_id VARCHAR(36) NOT NULL DEFAULT '' AFTER title;
