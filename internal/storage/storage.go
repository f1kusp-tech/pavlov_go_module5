package storage

import "errors"

var (
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrOrderPaid         = errors.New("order already paid")
	ErrProductInUse      = errors.New("product is referenced by an order")
	ErrNotFound          = errors.New("not found")
	ErrInvalidInput      = errors.New("invalid input")
	ErrEmailTaken        = errors.New("email already registered")
)
