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

type OrderDetail struct {
	Order
	Items        []OrderItem   `json:"items"`
	Transactions []Transaction `json:"transactions"`
}

type Transaction struct {
	ID        int            `json:"id"`
	Amount    pgtype.Numeric `json:"amount"`
	Status    string         `json:"status"`
	CreatedAt time.Time      `json:"created_at"`
}

type PopularProduct struct {
	ProductID int    `json:"product_id"`
	Name      string `json:"name"`
	TotalSold int64  `json:"total_sold"`
}
