package postgres

import (
	"context"
	"os"
	"testing"
	"time"

	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
)

func TestNewRejectsInvalidTimeout(t *testing.T) {
	_, err := New(t.Context(), "", 0)
	require.Error(t, err)
}

func TestPostgres(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("run task integration to create a test database")
	}
	ctx := t.Context()
	s, err := New(ctx, dsn, 5*time.Second)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, s.Close()) })
	require.Equal(t, "petshop_test", s.db.Config().ConnConfig.Database)

	t.Run("products", func(t *testing.T) {
		products, err := s.GetAllProducts(ctx)
		require.NoError(t, err)
		require.Equal(t, []models.Product{}, products)
		var price pgtype.Numeric
		require.NoError(t, price.Scan("9007199254740993.01"))
		p := models.Product{Name: "Корм", Price: price, Stock: 4}
		id, err := s.CreateProduct(ctx, p)
		require.NoError(t, err)
		require.Positive(t, id)
		p.ID = id
		got, err := s.GetProductByID(ctx, id)
		require.NoError(t, err)
		require.Equal(t, p, got)
		products, err = s.GetAllProducts(ctx)
		require.NoError(t, err)
		require.Equal(t, []models.Product{p}, products)

		p.Name = "Миска"
		p.Stock = 0
		require.NoError(t, p.Price.Scan("0.29"))
		require.NoError(t, s.UpdateProduct(ctx, p))
		got, err = s.GetProductByID(ctx, id)
		require.NoError(t, err)
		require.Equal(t, p, got)
		require.NoError(t, s.DeleteProduct(ctx, id))
		_, err = s.GetProductByID(ctx, id)
		require.ErrorIs(t, err, storage.ErrNotFound)
		require.ErrorIs(t, s.UpdateProduct(ctx, p), storage.ErrNotFound)
		require.ErrorIs(t, s.DeleteProduct(ctx, id), storage.ErrNotFound)
	})

	t.Run("users", func(t *testing.T) {
		users, err := s.GetAllUsers(ctx)
		require.NoError(t, err)
		require.Equal(t, []models.User{}, users)
		u := models.User{Name: "Анна", Email: "ann+shop@example.com"}
		require.NoError(t, s.CreateUser(ctx, u))
		require.ErrorIs(t, s.CreateUser(ctx, u), storage.ErrEmailTaken)
		got, err := s.GetUserByEmail(ctx, u.Email)
		require.NoError(t, err)
		require.Positive(t, got.ID)
		u.ID = got.ID
		require.Equal(t, u, got)
		users, err = s.GetAllUsers(ctx)
		require.NoError(t, err)
		require.Equal(t, []models.User{u}, users)
		_, err = s.GetUserByEmail(ctx, "missing@example.com")
		require.ErrorIs(t, err, storage.ErrNotFound)
	})

	t.Run("orders", func(t *testing.T) {
		ctx := t.Context()
		email := "orders@example.com"
		require.NoError(t, s.CreateUser(ctx, models.User{Name: "Ann", Email: email}))
		u, err := s.GetUserByEmail(ctx, email)
		require.NoError(t, err)
		empty, err := s.GetOrdersByUserEmail(ctx, email)
		require.NoError(t, err)
		require.Equal(t, []models.Order{}, empty)
		_, err = s.CreateOrder(ctx, models.Order{UserID: -1})
		require.ErrorIs(t, err, storage.ErrNotFound)
		id, err := s.CreateOrder(ctx, models.Order{UserID: u.ID})
		require.NoError(t, err)
		items, err := s.GetOrderItemsByOrderID(ctx, id)
		require.NoError(t, err)
		require.Equal(t, []models.OrderItem{}, items)
		var price pgtype.Numeric
		require.NoError(t, price.Scan("12.34"))
		pid, err := s.CreateProduct(ctx, models.Product{Name: "Ball", Price: price, Stock: 4})
		require.NoError(t, err)
		require.ErrorIs(t, s.AddOrderItem(ctx, models.OrderItem{OrderID: id, ProductID: -1, Quantity: 1}), storage.ErrNotFound)
		require.ErrorIs(t, s.AddOrderItem(ctx, models.OrderItem{OrderID: -1, ProductID: pid, Quantity: 1}), storage.ErrNotFound)
		item := models.OrderItem{OrderID: id, ProductID: pid, Quantity: 2}
		require.NoError(t, s.AddOrderItem(ctx, item))
		require.NoError(t, s.AddOrderItem(ctx, item))
		items, err = s.GetOrderItemsByOrderID(ctx, id)
		require.NoError(t, err)
		require.Len(t, items, 2)
		require.Less(t, items[0].ID, items[1].ID)
		item.ID = items[0].ID
		require.Equal(t, item, items[0])
		order, err := s.GetOrderByID(ctx, id)
		require.NoError(t, err)
		total, err := order.TotalPrice.MarshalJSON()
		require.NoError(t, err)
		require.JSONEq(t, "49.36", string(total))
		orders, err := s.GetOrdersByUserEmail(ctx, email)
		require.NoError(t, err)
		require.Equal(t, []models.Order{order}, orders)
		_, err = s.GetOrdersByUserEmail(ctx, "unknown@example.com")
		require.ErrorIs(t, err, storage.ErrNotFound)
		require.ErrorIs(t, s.DeleteProduct(ctx, pid), storage.ErrProductInUse)
		product, err := s.GetProductByID(ctx, pid)
		require.NoError(t, err)
		require.Equal(t, 4, product.Stock)
		_, err = s.GetOrderItemsByOrderID(ctx, -1)
		require.ErrorIs(t, err, storage.ErrNotFound)
		_, err = s.GetOrderByID(ctx, -1)
		require.ErrorIs(t, err, storage.ErrNotFound)
	})

	t.Run("checkout", func(t *testing.T) { testCheckout(t, s) })

	t.Run("analytics", func(t *testing.T) { testAnalytics(t, s) })

	t.Run("query deadline", func(t *testing.T) {
		// Hold the only connection so the next operation must wait for its deadline.
		limited, err := New(ctx, dsn+"&pool_max_conns=1", 5*time.Second)
		require.NoError(t, err)
		defer limited.db.Close()
		conn, err := limited.db.Acquire(ctx)
		require.NoError(t, err)
		defer conn.Release()
		limited.timeout = 100 * time.Millisecond
		parent, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		_, err = limited.GetAllProducts(parent)
		require.ErrorIs(t, err, context.DeadlineExceeded)
		require.NoError(t, parent.Err())
		cancel()
		_, err = limited.GetAllUsers(parent)
		require.ErrorIs(t, err, context.Canceled)
	})
}

func TestNewRequiresReachableDatabase(t *testing.T) {
	// An empty directory cannot contain a running PostgreSQL socket.
	s, err := New(t.Context(), "host='"+t.TempDir()+"' dbname=petshop_test sslmode=disable", time.Second)
	require.Nil(t, s)
	require.ErrorContains(t, err, "ping:")
}
