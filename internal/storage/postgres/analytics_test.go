package postgres

import (
	"testing"

	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
)

func testAnalytics(t *testing.T, s *Storage) {
	ctx := t.Context()
	email := "history@example.com"
	_, err := s.GetUserOrderHistory(ctx, email)
	require.ErrorIs(t, err, storage.ErrNotFound)
	require.NoError(t, s.CreateUser(ctx, models.User{Name: "Ann", Email: email}))
	history, err := s.GetUserOrderHistory(ctx, email)
	require.NoError(t, err)
	require.Equal(t, []models.OrderDetail{}, history)
	u, err := s.GetUserByEmail(ctx, email)
	require.NoError(t, err)
	empty, err := s.CreateOrder(ctx, models.Order{UserID: u.ID})
	require.NoError(t, err)
	var price pgtype.Numeric
	require.NoError(t, price.Scan("0.29"))
	product := models.Product{Name: "Toy", Price: price, Stock: 20}
	a, err := s.CreateProduct(ctx, product)
	require.NoError(t, err)
	b, err := s.CreateProduct(ctx, product)
	require.NoError(t, err)
	draft, err := s.CreateOrder(ctx, models.Order{UserID: u.ID})
	require.NoError(t, err)
	require.NoError(t, s.AddOrderItem(ctx, models.OrderItem{OrderID: draft, ProductID: b, Quantity: 10}))
	first, err := s.PlaceOrder(ctx, email, []models.OrderItem{{ProductID: a, Quantity: 3}, {ProductID: b, Quantity: 5}})
	require.NoError(t, err)
	_, err = s.db.Exec(ctx, "INSERT INTO transactions(order_id,amount,status) VALUES ($1,0,'failed')", first)
	require.NoError(t, err)
	second, err := s.PlaceOrder(ctx, email, []models.OrderItem{{ProductID: a, Quantity: 2}})
	require.NoError(t, err)
	history, err = s.GetUserOrderHistory(ctx, email)
	require.NoError(t, err)
	require.Len(t, history, 4)
	require.Equal(t, second, history[0].ID)
	require.Equal(t, first, history[1].ID)
	require.Len(t, history[1].Items, 2)
	payments := history[1].Transactions
	require.Len(t, payments, 2)
	require.Equal(t, "paid", payments[0].Status)
	require.Equal(t, "failed", payments[1].Status)
	require.False(t, payments[0].CreatedAt.IsZero())
	amount, err := payments[0].Amount.MarshalJSON()
	require.NoError(t, err)
	require.JSONEq(t, "2.32", string(amount))
	require.Equal(t, draft, history[2].ID)
	require.Equal(t, []models.Transaction{}, history[2].Transactions)
	require.Equal(t, empty, history[3].ID)
	require.Equal(t, []models.OrderItem{}, history[3].Items)
	products, err := s.GetPopularProducts(ctx)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(products), 2)
	require.Equal(t, []models.PopularProduct{{ProductID: a, Name: "Toy", TotalSold: 5}, {ProductID: b, Name: "Toy", TotalSold: 5}}, products[:2])
}
