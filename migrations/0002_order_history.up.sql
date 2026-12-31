CREATE INDEX idx_orders_user_created ON orders (user_id, created_at DESC, id DESC);
CREATE INDEX idx_order_items_order ON order_items (order_id, id);
CREATE INDEX idx_transactions_order ON transactions (order_id, created_at, id);
