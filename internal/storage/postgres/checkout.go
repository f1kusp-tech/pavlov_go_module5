package postgres

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"

	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"

	"github.com/jackc/pgx/v5"
)

func (s *Storage) PlaceOrder(ctx context.Context, userEmail string, items []models.OrderItem) (int, error) {
	if userEmail == "" || len(items) == 0 {
		return 0, storage.ErrInvalidInput
	}
	for _, i := range items {
		if i.ProductID <= 0 || i.ProductID > math.MaxInt32 || i.Quantity <= 0 || i.Quantity > math.MaxInt32 {
			return 0, storage.ErrInvalidInput
		}
	}
	// Блокируем товары в одном порядке даже при разном порядке позиций в запросах.
	sorted := slices.Clone(items)
	slices.SortFunc(sorted, func(a, b models.OrderItem) int { return cmp.Compare(a.ProductID, b.ProductID) })
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	var id int
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var uid int
		err := tx.QueryRow(ctx, "SELECT id FROM users WHERE email=$1", userEmail).Scan(&uid)
		if errors.Is(err, pgx.ErrNoRows) {
			return storage.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lookup customer: %w", err)
		}
		for _, item := range sorted {
			if err := reserveStock(ctx, tx, item); err != nil {
				return err
			}
		}
		err = tx.QueryRow(ctx, "INSERT INTO orders (user_id,total_price) VALUES ($1,0) RETURNING id", uid).Scan(&id)
		if err != nil {
			return fmt.Errorf("insert order: %w", err)
		}
		for _, item := range items {
			result, err := tx.Exec(ctx, "INSERT INTO order_items (order_id,product_id,quantity) VALUES ($1,$2,$3)", id, item.ProductID, item.Quantity)
			if err != nil {
				return fmt.Errorf("insert item: %w", err)
			}
			if result.RowsAffected() != 1 {
				return errors.New("order item was not inserted")
			}
		}
		// Цены заблокированных товаров не изменятся до конца транзакции.
		payment, err := tx.Exec(ctx, `
 WITH priced AS (
   UPDATE orders SET total_price = (
     SELECT SUM(p.price * i.quantity)
     FROM order_items i JOIN products p ON p.id = i.product_id
     WHERE i.order_id = $1
   ) WHERE id = $1 RETURNING id, total_price
 )
 INSERT INTO transactions (order_id, amount, status)
 SELECT id, total_price, 'paid' FROM priced`, id)
		if err != nil {
			return fmt.Errorf("record payment: %w", err)
		}
		if payment.RowsAffected() != 1 {
			return errors.New("payment was not recorded")
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("place order: %w", err)
	}
	return id, nil
}

func reserveStock(ctx context.Context, tx pgx.Tx, item models.OrderItem) error {
	cmd, err := tx.Exec(ctx, `UPDATE products SET stock=stock-$1 WHERE id=$2 AND stock >= $1`, item.Quantity, item.ProductID)
	if err != nil {
		return fmt.Errorf("reserve stock: %w", err)
	}
	if cmd.RowsAffected() == 1 {
		return nil
	}
	var exists bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM products WHERE id=$1)", item.ProductID).Scan(&exists); err != nil {
		return fmt.Errorf("check product: %w", err)
	}
	if !exists {
		return storage.ErrNotFound
	}
	return storage.ErrInsufficientStock
}
