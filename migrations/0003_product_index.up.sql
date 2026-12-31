-- UNIQUE на users.email уже создаёт индекс для поиска по email.
DROP INDEX IF EXISTS idx_users_email;
CREATE INDEX idx_order_items_product_id ON order_items (product_id);
