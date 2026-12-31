package handlers

import (
	"context"
	"log/slog"
	"net/http/httptest"
	"testing"

	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"

	"github.com/go-chi/chi"
	"github.com/stretchr/testify/require"
)

type analyticsStub struct{ err error }

func (s analyticsStub) GetUserOrderHistory(_ context.Context, email string) ([]models.OrderDetail, error) {
	if email != "a+b@example.com" {
		return nil, storage.ErrNotFound
	}
	return []models.OrderDetail{}, s.err
}
func (s analyticsStub) GetPopularProducts(context.Context) ([]models.PopularProduct, error) {
	return []models.PopularProduct{{ProductID: 1, Name: "Toy", TotalSold: 4}}, s.err
}

func TestAnalytics(t *testing.T) {
	for _, tc := range []struct {
		path   string
		err    error
		status int
		body   string
	}{
		{"/users/a%2Bb@example.com/history", nil, 200, "[]"},
		{"/users/unknown@example.com/history", nil, 404, ""},
		{"/users/a+b@example.com/history?extra=1", nil, 400, ""},
		{"/users/bad/history", nil, 400, ""},
		{"/users/bad@/history", nil, 400, ""},
		{"/users/a%2Bb@example.com/history", context.DeadlineExceeded, 500, ""},
		{"/products/popular", nil, 200, `[{"product_id":1,"name":"Toy","total_sold":4}]`},
		{"/products/popular?limit=x", nil, 400, ""},
		{"/products/popular", context.DeadlineExceeded, 500, ""},
	} {
		t.Run(tc.path, func(t *testing.T) {
			r := chi.NewRouter()
			RegisterAnalytics(r, slog.Default(), analyticsStub{tc.err})
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
			require.Equal(t, tc.status, w.Code)
			if tc.body != "" {
				require.JSONEq(t, tc.body, w.Body.String())
			}
		})
	}
}
