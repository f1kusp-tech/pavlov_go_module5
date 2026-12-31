package order

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"

	"go-pet-shop/internal/handlers"
	"go-pet-shop/internal/models"

	"github.com/go-chi/chi"
	"github.com/go-chi/render"
)

type Orders interface {
	PlaceOrder(context.Context, string, []models.OrderItem) (int, error)
	CreateOrder(context.Context, models.Order) (int, error)
	AddOrderItem(context.Context, models.OrderItem) error
	GetOrderByID(context.Context, int) (models.Order, error)
	GetOrdersByUserEmail(context.Context, string) ([]models.Order, error)
	GetOrderItemsByOrderID(context.Context, int) ([]models.OrderItem, error)
}

type Handler struct {
	log     *slog.Logger
	storage Orders
}

func New(log *slog.Logger, storage Orders) *Handler {
	return &Handler{log: log, storage: storage}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/orders/checkout", h.PlaceOrder)
	r.Post("/orders", h.CreateOrder)
	r.Get("/orders", h.GetOrdersByUserEmail)
	r.Get("/orders/{id}", h.GetOrderByID)
	r.Post("/orders/{id}/items", h.AddOrderItem)
	r.Get("/orders/{id}/items", h.GetOrderItemsByOrderID)
}

func orderID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 32)
	if err != nil || id <= 0 {
		handlers.BadRequest(w, r, "Order ID must be a positive integer")
		return 0, false
	}
	return int(id), true
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var input struct {
		UserID int32 `json:"user_id"`
	}
	if !handlers.Decode(w, r, &input) {
		return
	}
	if input.UserID <= 0 {
		handlers.BadRequest(w, r, "Positive user_id required")
		return
	}
	id, err := h.storage.CreateOrder(r.Context(), models.Order{UserID: int(input.UserID)})
	if err != nil {
		handlers.StorageError(w, r, h.log, err)
		return
	}
	render.Status(r, http.StatusCreated)
	render.JSON(w, r, map[string]int{"id": id})
}

func (h *Handler) AddOrderItem(w http.ResponseWriter, r *http.Request) {
	id, ok := orderID(w, r)
	if !ok {
		return
	}
	var input struct {
		ProductID int32 `json:"product_id"`
		Quantity  int32 `json:"quantity"`
	}
	if !handlers.Decode(w, r, &input) {
		return
	}
	if input.ProductID <= 0 || input.Quantity <= 0 {
		handlers.BadRequest(w, r, "Positive product_id and quantity required")
		return
	}
	item := models.OrderItem{OrderID: id, ProductID: int(input.ProductID), Quantity: int(input.Quantity)}
	if err := h.storage.AddOrderItem(r.Context(), item); err != nil {
		handlers.StorageError(w, r, h.log, err)
		return
	}
	render.Status(r, http.StatusCreated)
	render.JSON(w, r, map[string]string{"status": "Order item added"})
}

func (h *Handler) GetOrderByID(w http.ResponseWriter, r *http.Request) {
	id, ok := orderID(w, r)
	if !ok {
		return
	}
	order, err := h.storage.GetOrderByID(r.Context(), id)
	if err != nil {
		handlers.StorageError(w, r, h.log, err)
		return
	}
	render.JSON(w, r, order)
}

func (h *Handler) GetOrdersByUserEmail(w http.ResponseWriter, r *http.Request) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	emails := query["email"]
	if err != nil || len(query) != 1 || len(emails) != 1 || !handlers.ValidEmail(emails[0]) {
		handlers.BadRequest(w, r, "One valid email required")
		return
	}
	orders, err := h.storage.GetOrdersByUserEmail(r.Context(), emails[0])
	if err != nil {
		handlers.StorageError(w, r, h.log, err)
		return
	}
	render.JSON(w, r, orders)
}

func (h *Handler) GetOrderItemsByOrderID(w http.ResponseWriter, r *http.Request) {
	id, ok := orderID(w, r)
	if !ok {
		return
	}
	items, err := h.storage.GetOrderItemsByOrderID(r.Context(), id)
	if err != nil {
		handlers.StorageError(w, r, h.log, err)
		return
	}
	render.JSON(w, r, items)
}

func (h *Handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email string `json:"email"`
		Items []struct {
			ProductID int32 `json:"product_id"`
			Quantity  int32 `json:"quantity"`
		} `json:"items"`
	}
	if !handlers.Decode(w, r, &input) {
		return
	}
	if !handlers.ValidEmail(input.Email) || len(input.Items) == 0 {
		handlers.BadRequest(w, r, "Valid email and non-empty items required")
		return
	}
	items := make([]models.OrderItem, 0, len(input.Items))
	for _, i := range input.Items {
		if i.ProductID <= 0 || i.Quantity <= 0 {
			handlers.BadRequest(w, r, "Positive product_id and quantity required")
			return
		}
		items = append(items, models.OrderItem{ProductID: int(i.ProductID), Quantity: int(i.Quantity)})
	}
	id, err := h.storage.PlaceOrder(r.Context(), input.Email, items)
	if err != nil {
		handlers.StorageError(w, r, h.log, err)
		return
	}
	render.Status(r, http.StatusCreated)
	render.JSON(w, r, map[string]int{"id": id})
}
