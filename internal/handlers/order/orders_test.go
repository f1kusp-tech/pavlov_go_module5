package order

import (
	"context"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"

	"github.com/go-chi/chi"
	"github.com/stretchr/testify/require"
)

type fakeOrders struct{ t *testing.T }

func (f fakeOrders) CreateOrder(_ context.Context, o models.Order) (int, error) {
	require.Equal(f.t, 3, o.UserID)
	return 7, nil
}
func (f fakeOrders) AddOrderItem(_ context.Context, i models.OrderItem) error {
	require.Equal(f.t, models.OrderItem{OrderID: 7, ProductID: 2, Quantity: 4}, i)
	return nil
}
func (f fakeOrders) GetOrderByID(_ context.Context, id int) (models.Order, error) {
	if id == 8 {
		return models.Order{}, storage.ErrNotFound
	}
	if id == 9 {
		return models.Order{}, context.DeadlineExceeded
	}
	return models.Order{ID: id}, nil
}
func (f fakeOrders) GetOrdersByUserEmail(_ context.Context, email string) ([]models.Order, error) {
	require.Equal(f.t, "a+b@example.com", email)
	return []models.Order{}, nil
}
func (f fakeOrders) GetOrderItemsByOrderID(_ context.Context, id int) ([]models.OrderItem, error) {
	require.Equal(f.t, 7, id)
	return []models.OrderItem{}, nil
}

func TestOrders(t *testing.T) {
	for _, tc := range []struct {
		method, path, body string
		code               int
		want               string
	}{
		{"POST", "/orders/checkout", `{"email":"bad","items":[{"product_id":2,"quantity":1}]}`, 400, ""},
		{"POST", "/orders/checkout", `{"email":"a@example.com","items":[{"product_id":2,"quantity":1,"price":0}]}`, 400, ""},
		{"POST", "/orders/checkout", `{"email":"missing@example.com","items":[{"product_id":2,"quantity":1}]}`, 404, ""},
		{"POST", "/orders/checkout", `{"email":"error@example.com","items":[{"product_id":2,"quantity":1}]}`, 500, ""},
		{"POST", "/orders/checkout", `{"email":"a@example.com","items":[{"product_id":2,"quantity":1}]}`, 201, `{"id":9}`},
		{"POST", "/orders/checkout", `{"email":"a@example.com","items":[{"product_id":2,"quantity":3}]}`, 409, ""},
		{"POST", "/orders/checkout", `{"email":"a@example.com","items":[]}`, 400, ""},
		{"POST", "/orders/checkout", `{"email":"a@example.com","items":[{"product_id":2,"quantity":-1}]}`, 400, ""},
		{"POST", "/orders", `{"user_id":3}`, 201, `{"id":7}`},
		{"POST", "/orders", `{"user_id":0}`, 400, ""},
		{"POST", "/orders", `{"user_id":3,"total_price":1}`, 400, ""},
		{"POST", "/orders/7/items", `{"product_id":2,"quantity":4}`, 201, ""},
		{"POST", "/orders/7/items", `{"product_id":2,"quantity":0}`, 400, ""},
		{"POST", "/orders/7/items", "{", 400, ""},
		{"GET", "/orders/7", "", 200, ""},
		{"GET", "/orders/8", "", 404, ""},
		{"GET", "/orders/9", "", 500, ""},
		{"GET", "/orders/7/items", "", 200, "[]"},
		{"GET", "/orders/-1/items", "", 400, ""},
		{"GET", "/orders?email=a%2Bb@example.com", "", 200, "[]"},
		{"GET", "/orders?email=x", "", 400, ""},
		{"GET", "/orders", "", 400, ""},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			router := chi.NewRouter()
			New(slog.Default(), fakeOrders{t}).RegisterRoutes(router)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
			require.Equal(t, tc.code, w.Code, w.Body.String())
			if tc.want != "" {
				require.JSONEq(t, tc.want, w.Body.String())
			}
		})
	}
}

func (f fakeOrders) PlaceOrder(_ context.Context, email string, items []models.OrderItem) (int, error) {
	switch email {
	case "missing@example.com":
		return 0, storage.ErrNotFound
	case "error@example.com":
		return 0, context.DeadlineExceeded
	}
	require.Equal(f.t, "a@example.com", email)
	require.Len(f.t, items, 1)
	require.Equal(f.t, 2, items[0].ProductID)
	if items[0].Quantity > 1 {
		return 0, storage.ErrInsufficientStock
	}
	return 9, nil
}
