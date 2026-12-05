-- Repairs installations where GORM created product_id as TEXT/LONGTEXT before the index existed.
ALTER TABLE orders
    MODIFY COLUMN product_id VARCHAR(36) NULL;

SET @has_product_id_index := (
    SELECT COUNT(*)
    FROM information_schema.statistics
    WHERE table_schema = DATABASE()
      AND table_name = 'orders'
      AND index_name = 'idx_orders_product_id'
);
SET @create_product_id_index := IF(
    @has_product_id_index = 0,
    'CREATE INDEX idx_orders_product_id ON orders (product_id)',
    'SELECT 1'
);
PREPARE product_id_index_statement FROM @create_product_id_index;
EXECUTE product_id_index_statement;
DEALLOCATE PREPARE product_id_index_statement;
