package product

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"go-pet-shop/internal/handlers"
	"go-pet-shop/internal/models"

	"github.com/go-chi/chi"
	"github.com/go-chi/render"
	"github.com/jackc/pgx/v5/pgtype"
)

type Products interface {
	GetProductByID(ctx context.Context, id int) (models.Product, error)
	GetAllProducts(ctx context.Context) ([]models.Product, error)
	CreateProduct(ctx context.Context, product models.Product) (int, error)
	DeleteProduct(ctx context.Context, id int) error
	UpdateProduct(ctx context.Context, product models.Product) error
}

type Handler struct {
	log     *slog.Logger
	storage Products
}

func New(log *slog.Logger, storage Products) *Handler {
	return &Handler{
		log:     log,
		storage: storage,
	}
}

func productID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 32)
	if err != nil || id <= 0 {
		handlers.BadRequest(w, r, "Product ID must be a positive integer")
		return 0, false
	}
	return int(id), true
}

// PostgreSQL NUMERIC supports 131072 integral and 16383 fractional digits.
func validPrice(price pgtype.Numeric) bool {
	if !price.Valid || price.Int == nil || price.Int.Sign() < 0 {
		return false
	}
	return price.Exp >= -16383 && len(price.Int.String())+int(price.Exp) <= 131072
}

func readProduct(w http.ResponseWriter, r *http.Request) (models.Product, bool) {
	var input struct {
		ID    int
		Name  string
		Price pgtype.Numeric
		Stock *int32
	}
	if !handlers.Decode(w, r, &input) {
		return models.Product{}, false
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || strings.ContainsRune(name, 0) {
		handlers.BadRequest(w, r, "Product name is required")
		return models.Product{}, false
	}
	if !validPrice(input.Price) {
		handlers.BadRequest(w, r, "Price must be a non-negative decimal number")
		return models.Product{}, false
	}
	if input.Stock == nil || *input.Stock < 0 {
		handlers.BadRequest(w, r, "Stock must be a non-negative integer")
		return models.Product{}, false
	}
	return models.Product{Name: name, Price: input.Price, Stock: int(*input.Stock)}, true
}

func (h *Handler) GetAllProducts(w http.ResponseWriter, r *http.Request) {
	items, err := h.storage.GetAllProducts(r.Context())
	if err != nil {
		handlers.StorageError(w, r, h.log, err)
		return
	}
	render.JSON(w, r, items)
}

func (h *Handler) GetProductByID(w http.ResponseWriter, r *http.Request) {
	id, ok := productID(w, r)
	if !ok {
		return
	}
	p, err := h.storage.GetProductByID(r.Context(), id)
	if err != nil {
		handlers.StorageError(w, r, h.log, err)
		return
	}
	render.JSON(w, r, p)
}

func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	p, ok := readProduct(w, r)
	if !ok {
		return
	}
	id, err := h.storage.CreateProduct(r.Context(), p)
	if err != nil {
		handlers.StorageError(w, r, h.log, err)
		return
	}
	p.ID = id
	render.Status(r, http.StatusCreated)
	render.JSON(w, r, map[string]any{"status": "Product created successfully", "id": id, "product": p})
}

func (h *Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := productID(w, r)
	if !ok {
		return
	}
	p, ok := readProduct(w, r)
	if !ok {
		return
	}
	p.ID = id
	if err := h.storage.UpdateProduct(r.Context(), p); err != nil {
		handlers.StorageError(w, r, h.log, err)
		return
	}
	render.JSON(w, r, map[string]any{"status": "Product updated successfully", "id": id, "product": p})
}

func (h *Handler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id, ok := productID(w, r)
	if !ok {
		return
	}
	if err := h.storage.DeleteProduct(r.Context(), id); err != nil {
		handlers.StorageError(w, r, h.log, err)
		return
	}
	render.JSON(w, r, map[string]any{"status": "Product deleted successfully", "id": id, "message": fmt.Sprintf("Product with ID %d has been deleted", id)})
}
