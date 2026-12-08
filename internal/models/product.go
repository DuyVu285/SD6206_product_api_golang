package models

import (
	"encoding/json"
	"time"
)

type Product struct {
	ID          int64       `json:"id"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Price       json.Number `json:"price"`
	Quantity    int32       `json:"quantity"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// Keep the original price token for exact cent validation. A quantity pointer
// distinguishes an omitted value from zero.
type ProductInput struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Price       json.RawMessage `json:"price"`
	Quantity    *int64          `json:"quantity"`
}

type ProductValues struct {
	Name        string
	Description string
	PriceCents  int64
	Quantity    int32
}
