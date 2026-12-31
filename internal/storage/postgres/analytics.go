package postgres

import (
	"context"
	"fmt"
	"time"

	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"

	"github.com/jackc/pgx/v5"
)

func (s *Storage) GetUserOrderHistory(ctx context.Context, email string) ([]models.OrderDetail, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	// Собираем позиции и платежи отдельно, чтобы несколько платежей не дублировали позиции.
	rows, err := s.db.Query(ctx, `
 SELECT u.id, o.id, o.total_price, o.created_at,
        COALESCE(lines.items, '[]'), COALESCE(payments.transactions, '[]')
 FROM users u
 LEFT JOIN orders o ON o.user_id = u.id
 LEFT JOIN LATERAL (
     SELECT json_agg(json_build_object(
         'id', i.id, 'order_id', i.order_id, 'product_id', i.product_id, 'quantity', i.quantity
     ) ORDER BY i.id) AS items
     FROM order_items i WHERE i.order_id = o.id
 ) lines ON true
 LEFT JOIN LATERAL (
     SELECT json_agg(json_build_object(
         'id', t.id, 'amount', t.amount, 'status', t.status,
         'created_at', t.created_at AT TIME ZONE 'UTC'
     ) ORDER BY t.created_at, t.id) AS transactions
     FROM transactions t WHERE t.order_id = o.id
 ) payments ON true
 WHERE u.email = $1
 ORDER BY o.created_at DESC, o.id DESC`, email)
	if err != nil {
		return nil, fmt.Errorf("query order history: %w", err)
	}
	defer rows.Close()
	var history []models.OrderDetail
	for rows.Next() {
		var detail models.OrderDetail
		var id *int
		var created *time.Time
		if err := rows.Scan(&detail.UserID, &id, &detail.TotalPrice, &created, &detail.Items, &detail.Transactions); err != nil {
			return nil, fmt.Errorf("scan order history: %w", err)
		}
		if id == nil {
			history = []models.OrderDetail{}
			continue
		}
		detail.ID = *id
		if created != nil {
			detail.CreatedAt = *created
		}
		history = append(history, detail)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read order history: %w", err)
	}
	if history == nil {
		return nil, storage.ErrNotFound
	}
	return history, nil
}

func (s *Storage) GetPopularProducts(ctx context.Context) ([]models.PopularProduct, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	// EXISTS учитывает каждую позицию один раз независимо от числа записей об оплате.
	rows, err := s.db.Query(ctx, `
 SELECT p.id, p.name, SUM(i.quantity) AS total_sold
 FROM products p JOIN order_items i ON i.product_id = p.id
 WHERE EXISTS (
     SELECT 1 FROM transactions t WHERE t.order_id = i.order_id AND t.status = 'paid'
 )
 GROUP BY p.id, p.name
 ORDER BY total_sold DESC, p.id`)
	if err != nil {
		return nil, fmt.Errorf("query popular products: %w", err)
	}
	products, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.PopularProduct])
	if err != nil {
		return nil, fmt.Errorf("read popular products: %w", err)
	}
	return products, nil
}
