package product

import (
	"context"
	"errors"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"

	"github.com/go-chi/chi"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
)

// Get Product - Ready
func TestGetAllProducts_Success(t *testing.T) {
	// Мокаем storage — он вернёт один продукт.
	mock := &ProductsMock{
		GetAllProductsFunc: func(ctx context.Context) ([]models.Product, error) {
			return []models.Product{
				{ID: 1, Name: "Dog Food", Price: pgtype.Numeric{Int: big.NewInt(15), Valid: true}},
			}, nil
		},
	}

	// Создаем HTTP-запрос GET /products
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод GetAllProducts, который является http.HandlerFunc
	handler.GetAllProducts(w, req)

	// Проверяем HTTP-код
	require.JSONEq(t, `[{"ID":1,"Name":"Dog Food","Price":15,"Stock":0}]`, w.Body.String())
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}
func TestGetAllProducts_Error(t *testing.T) {
	// Мокаем storage — он будет возвращать ошибку
	mock := &ProductsMock{
		GetAllProductsFunc: func(ctx context.Context) ([]models.Product, error) {
			return nil, errors.New("DB error")
		},
	}

	// Создаем запрос
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.GetAllProducts(w, req)

	// Ожидаем HTTP 500
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestProductRoutes(t *testing.T) {
	const body = `{"name":"Ball","price":3.5,"stock":0}`
	dbErr := errors.New("connection not found")
	for _, tc := range []struct {
		method, path, body string
		err                error
		status             int
	}{
		{"POST", "/products", body, nil, 201},
		{"POST", "/products", body, dbErr, 500},
		{"POST", "/products", "{", nil, 400},
		{"POST", "/products", `{"name":"Ball","stock":0}`, nil, 400},
		{"POST", "/products", `{"name":"Ball","price":3}`, nil, 400},
		{"POST", "/products", `{"name":"Ball","price":"NaN","stock":1}`, nil, 400},
		{"POST", "/products", `{"name":"Ball","price":null,"stock":1}`, nil, 400},
		{"POST", "/products", `{"name":"Ball","price":1,"stock":1,"other":2}`, nil, 400},
		{"PUT", "/products/abc", body, nil, 400},
		{"POST", "/products", body + "{}", nil, 400},
		{"POST", "/products", `{"name":" ","price":1,"stock":1}`, nil, 400},
		{"POST", "/products", `{"name":"Ball","price":-1,"stock":1}`, nil, 400},
		{"GET", "/products/7", "", nil, 200},
		{"GET", "/products/7", "", storage.ErrNotFound, 404},
		{"GET", "/products/7", "", dbErr, 500},
		{"GET", "/products/abc", "", nil, 400},
		{"GET", "/products/2147483648", "", nil, 400},
		{"PUT", "/products/7", body, nil, 200},
		{"PUT", "/products/7", body, dbErr, 500},
		{"PUT", "/products/7", body, storage.ErrNotFound, 404},
		{"PUT", "/products/7", "{", nil, 400},
		{"PUT", "/products/7", `{"name":"Ball","price":3,"stock":-1}`, nil, 400},
		{"DELETE", "/products/7", "", nil, 200},
		{"DELETE", "/products/7", "", dbErr, 500},
		{"DELETE", "/products/7", "", storage.ErrNotFound, 404},
		{"DELETE", "/products/0", "", nil, 400},
	} {
		t.Run(tc.method+" "+tc.path+" "+http.StatusText(tc.status), func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			called := false
			check := func(id int) {
				called = true
				require.Equal(t, 7, id)
			}
			mock := &ProductsMock{
				CreateProductFunc: func(_ context.Context, p models.Product) (int, error) {
					called = true
					require.Equal(t, models.Product{Name: "Ball", Price: pgtype.Numeric{Int: big.NewInt(35), Exp: -1, Valid: true}}, p)
					return 7, tc.err
				},
				GetProductByIDFunc: func(_ context.Context, id int) (models.Product, error) {
					check(id)
					return models.Product{ID: id, Name: "Ball", Price: pgtype.Numeric{Int: big.NewInt(35), Exp: -1, Valid: true}}, tc.err
				},
				UpdateProductFunc: func(_ context.Context, p models.Product) error {
					check(p.ID)
					require.Equal(t, "Ball", p.Name)
					return tc.err
				},
				DeleteProductFunc: func(_ context.Context, id int) error { check(id); return tc.err },
			}
			h := New(slog.Default(), mock)
			router := chi.NewRouter()
			router.Get("/products/{id}", h.GetProductByID)
			router.Post("/products", h.CreateProduct)
			router.Put("/products/{id}", h.UpdateProduct)
			router.Delete("/products/{id}", h.DeleteProduct)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			require.Equal(t, tc.status, w.Code)
			require.Equal(t, tc.status != 400, called)
			require.NotContains(t, w.Body.String(), dbErr.Error())
			if tc.status < 300 {
				checkProductResponse(t, tc.method, w.Body.String())
			} else {
				require.Contains(t, w.Body.String(), `"error"`)
			}
		})
	}
}

func checkProductResponse(t *testing.T, method, body string) {
	t.Helper()
	expected := map[string]string{
		"GET":    `{"ID":7,"Name":"Ball","Price":3.5,"Stock":0}`,
		"POST":   `{"status":"Product created successfully","id":7,"product":{"ID":7,"Name":"Ball","Price":3.5,"Stock":0}}`,
		"PUT":    `{"status":"Product updated successfully","id":7,"product":{"ID":7,"Name":"Ball","Price":3.5,"Stock":0}}`,
		"DELETE": `{"status":"Product deleted successfully","id":7,"message":"Product with ID 7 has been deleted"}`,
	}
	require.JSONEq(t, expected[method], body)
}

func TestProductPriceJSON(t *testing.T) {
	for _, price := range []string{"0", "0.29", "9007199254740993.01"} {
		t.Run(price, func(t *testing.T) {
			body := `{"name":"Ball","price":` + price + `,"stock":0}`
			w := httptest.NewRecorder()
			p, ok := readProduct(w, httptest.NewRequest(http.MethodPost, "/products", strings.NewReader(body)))
			require.True(t, ok)
			raw, err := p.Price.MarshalJSON()
			require.NoError(t, err)
			require.Equal(t, price, string(raw))
		})
	}
}
