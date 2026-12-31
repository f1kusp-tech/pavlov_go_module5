package handlers

import (
	"context"
	"log/slog"
	"net/http"

	"go-pet-shop/internal/models"

	"github.com/go-chi/chi"
	"github.com/go-chi/render"
)

type Analytics interface {
	GetUserOrderHistory(context.Context, string) ([]models.OrderDetail, error)
	GetPopularProducts(context.Context) ([]models.PopularProduct, error)
}

func RegisterAnalytics(r chi.Router, log *slog.Logger, db Analytics) {
	r.Get("/users/{email}/history", func(w http.ResponseWriter, r *http.Request) {
		email, ok := EmailFromPath(w, r)
		if !ok {
			return
		}
		history, err := db.GetUserOrderHistory(r.Context(), email)
		if err != nil {
			StorageError(w, r, log, err)
			return
		}
		render.JSON(w, r, history)
	})
	r.Get("/products/popular", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" {
			BadRequest(w, r, "No query parameters expected")
			return
		}
		products, err := db.GetPopularProducts(r.Context())
		if err != nil {
			StorageError(w, r, log, err)
			return
		}
		render.JSON(w, r, products)
	})
}
