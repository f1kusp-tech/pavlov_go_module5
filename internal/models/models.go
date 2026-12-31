package models

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type Product struct {
	ID    int
	Name  string
	Price pgtype.Numeric
	Stock int // количество на складе
}

type User struct {
	ID    int
	Name  string
	Email string
}

type Order struct {
	ID         int            `json:"id"`
	UserID     int            `json:"user_id"`
	TotalPrice pgtype.Numeric `json:"total_price"`
	CreatedAt  time.Time      `json:"created_at"`
}

type OrderItem struct {
	ID        int `json:"id"`
	OrderID   int `json:"order_id"`
	ProductID int `json:"product_id"`
	Quantity  int `json:"quantity"`
}
