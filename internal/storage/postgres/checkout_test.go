package postgres

import (
	"testing"

	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
)

func testCheckout(t *testing.T, s *Storage) {
	ctx := t.Context()
	email := "checkout@example.com"
	require.NoError(t, s.CreateUser(ctx, models.User{Name: "Ann", Email: email}))
	product := func(name, amount string, stock int) int {
		var price pgtype.Numeric
		require.NoError(t, price.Scan(amount))
		id, err := s.CreateProduct(ctx, models.Product{Name: name, Price: price, Stock: stock})
		require.NoError(t, err)
		return id
	}
	a, b := product("A", "0.29", 4), product("B", "5.15", 1)
	items := []models.OrderItem{{ProductID: a, Quantity: 2}, {ProductID: b, Quantity: 1}}
	snapshot := func() []int {
		var x, y, orders, lines, payments int
		err := s.db.QueryRow(ctx, `SELECT (SELECT stock FROM products WHERE id=$1),
 (SELECT stock FROM products WHERE id=$2),(SELECT count(*) FROM orders),
 (SELECT count(*) FROM order_items),(SELECT count(*) FROM transactions)`, a, b).Scan(&x, &y, &orders, &lines, &payments)
		require.NoError(t, err)
		return []int{x, y, orders, lines, payments}
	}
	before := snapshot()
	_, err := s.PlaceOrder(ctx, "missing@example.com", items)
	require.ErrorIs(t, err, storage.ErrNotFound)
	_, err = s.PlaceOrder(ctx, email, []models.OrderItem{items[0], {ProductID: 2147483647, Quantity: 1}})
	require.ErrorIs(t, err, storage.ErrNotFound)
	require.Equal(t, before, snapshot())
	_, err = s.PlaceOrder(ctx, email, []models.OrderItem{items[0], {ProductID: b, Quantity: 2}})
	require.ErrorIs(t, err, storage.ErrInsufficientStock)
	_, err = s.PlaceOrder(ctx, email, []models.OrderItem{items[0], {ProductID: a, Quantity: 3}})
	require.ErrorIs(t, err, storage.ErrInsufficientStock)
	require.Equal(t, before, snapshot())

	// Имитируем отказ записи оплаты после списания и создания позиций.
	_, err = s.db.Exec(ctx, "ALTER TABLE transactions ADD CONSTRAINT reject_payment CHECK (false) NOT VALID")
	require.NoError(t, err)
	id, err := s.PlaceOrder(ctx, email, items)
	_, cleanupErr := s.db.Exec(ctx, "ALTER TABLE transactions DROP CONSTRAINT reject_payment")
	require.NoError(t, cleanupErr)
	require.ErrorContains(t, err, "reject_payment")
	require.Zero(t, id)
	require.Equal(t, before, snapshot())

	// Два покупателя претендуют на последнюю единицу B.
	type result struct {
		id  int
		err error
	}
	start := make(chan struct{})
	results := make(chan result, 2)
	for range 2 {
		go func() {
			<-start
			id, err := s.PlaceOrder(ctx, email, items)
			results <- result{id, err}
		}()
	}
	close(start)
	win, lose := <-results, <-results
	if win.err != nil {
		win, lose = lose, win
	}
	require.NoError(t, win.err)
	require.ErrorIs(t, lose.err, storage.ErrInsufficientStock)
	require.ErrorIs(t, s.AddOrderItem(ctx, models.OrderItem{OrderID: win.id, ProductID: a, Quantity: 1}), storage.ErrOrderPaid)
	require.Equal(t, []int{2, 0, before[2] + 1, before[3] + 2, before[4] + 1}, snapshot())
	var paid bool
	err = s.db.QueryRow(ctx, `SELECT o.total_price=5.73 AND t.amount=o.total_price AND t.status='paid'
 FROM orders o JOIN transactions t ON t.order_id=o.id JOIN users u ON u.id=o.user_id
 WHERE o.id=$1 AND u.email=$2`, win.id, email).Scan(&paid)
	require.NoError(t, err)
	require.True(t, paid)
	lines, err := s.GetOrderItemsByOrderID(ctx, win.id)
	require.NoError(t, err)
	require.Len(t, lines, len(items))
	for n, line := range lines {
		require.Equal(t, items[n].ProductID, line.ProductID)
		require.Equal(t, items[n].Quantity, line.Quantity)
	}
}
