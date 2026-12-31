package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"

	"github.com/jackc/pgx/v5"
)

func (s *Storage) CreateOrder(ctx context.Context, order models.Order) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	var id int
	err := s.db.QueryRow(ctx, `INSERT INTO orders (user_id,total_price) VALUES ($1,0) RETURNING id`, order.UserID).Scan(&id)
	if foreignKeyViolation(err) {
		return 0, storage.ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("create order: %w", err)
	}
	return id, nil
}

func (s *Storage) AddOrderItem(ctx context.Context, item models.OrderItem) error {
	if item.Quantity <= 0 {
		return storage.ErrInvalidInput
	}
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	// Одна команда сохраняет позицию и увеличивает сумму по цене на момент добавления.
	cmd, err := s.db.Exec(ctx, `
 WITH added AS (
   INSERT INTO order_items (order_id, product_id, quantity)
   SELECT o.id, p.id, $3 FROM orders o CROSS JOIN products p
   WHERE o.id=$1 AND p.id=$2
     AND NOT EXISTS (SELECT 1 FROM transactions WHERE order_id=o.id AND status='paid')
   RETURNING order_id, product_id, quantity
 )
 UPDATE orders AS o
 SET total_price = o.total_price + p.price * a.quantity
 FROM added AS a JOIN products AS p ON p.id = a.product_id
 WHERE o.id = a.order_id`, item.OrderID, item.ProductID, item.Quantity)
	if foreignKeyViolation(err) {
		return storage.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("add order item: %w", err)
	}
	if cmd.RowsAffected() == 0 {
		var paid bool
		if err := s.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM transactions WHERE order_id=$1 AND status='paid')", item.OrderID).Scan(&paid); err != nil {
			return fmt.Errorf("check payment: %w", err)
		}
		if paid {
			return storage.ErrOrderPaid
		}
		return storage.ErrNotFound
	}
	return nil
}

func (s *Storage) GetOrderByID(ctx context.Context, id int) (models.Order, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	var order models.Order
	err := s.db.QueryRow(ctx, `
 SELECT id, user_id, total_price, created_at FROM orders WHERE id=$1`, id).
		Scan(&order.ID, &order.UserID, &order.TotalPrice, &order.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Order{}, storage.ErrNotFound
	}
	if err != nil {
		return models.Order{}, fmt.Errorf("get order: %w", err)
	}
	return order, nil
}

func (s *Storage) GetOrdersByUserEmail(ctx context.Context, email string) ([]models.Order, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	rows, err := s.db.Query(ctx, `
 SELECT o.id, u.id, o.total_price, o.created_at
 FROM users AS u LEFT JOIN orders AS o ON o.user_id = u.id
 WHERE u.email = $1 ORDER BY o.id`, email)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	defer rows.Close()
	var orders []models.Order
	for rows.Next() {
		var order models.Order
		var id *int
		var createdAt *time.Time
		if err := rows.Scan(&id, &order.UserID, &order.TotalPrice, &createdAt); err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}
		if id == nil {
			return []models.Order{}, nil
		}
		if createdAt != nil {
			order.CreatedAt = *createdAt
		}
		order.ID = *id
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read orders: %w", err)
	}
	if orders == nil {
		return nil, storage.ErrNotFound
	}
	return orders, nil
}

func (s *Storage) GetOrderItemsByOrderID(ctx context.Context, orderID int) ([]models.OrderItem, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	// LEFT JOIN различает пустой заказ (одна строка с NULL) и отсутствующий заказ.
	rows, err := s.db.Query(ctx, `
 SELECT i.id, i.product_id, i.quantity
 FROM orders AS o LEFT JOIN order_items AS i ON i.order_id = o.id
 WHERE o.id = $1 ORDER BY i.id`, orderID)
	if err != nil {
		return nil, fmt.Errorf("list order items: %w", err)
	}
	defer rows.Close()
	var items []models.OrderItem
	for rows.Next() {
		var id, productID, quantity *int
		if err := rows.Scan(&id, &productID, &quantity); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}
		if id == nil {
			return []models.OrderItem{}, nil
		}
		if productID == nil || quantity == nil {
			return nil, fmt.Errorf("incomplete order item %d", *id)
		}
		items = append(items, models.OrderItem{ID: *id, OrderID: orderID, ProductID: *productID, Quantity: *quantity})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read order items: %w", err)
	}
	if items == nil {
		return nil, storage.ErrNotFound
	}
	return items, nil
}
