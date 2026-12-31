package storage

import "errors"

var (
	ErrProductInUse = errors.New("product is referenced by an order")
	ErrNotFound     = errors.New("not found")
	ErrInvalidInput = errors.New("invalid input")
	ErrEmailTaken   = errors.New("email already registered")
)
