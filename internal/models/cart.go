package models

import (
	"time"
)

type Cart struct {
	ID        int        `json:"id"`
	UserID    *int       `json:"user_id"`
	SessionID string     `json:"session_id"`
	Items     []CartItem `json:"items,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type CartItem struct {
	ID                 int                    `json:"id"`
	CartID             int                    `json:"cart_id"`
	ProductID          int                    `json:"product_id"`
	ProductName        string                 `json:"product_name,omitempty"`
	ProductPrice       float64                `json:"product_price,omitempty"`
	ProductImage       string                 `json:"product_image,omitempty"`
	Quantity           int                    `json:"quantity"`
	SelectedAttributes map[string]interface{} `json:"selected_attributes"` // JSONB в PostgreSQL
	CreatedAt          time.Time              `json:"created_at"`
}

type AddToCartRequest struct {
	ProductID          int                    `json:"product_id" validate:"required"`
	Quantity           int                    `json:"quantity" validate:"required,gt=0"`
	SelectedAttributes map[string]interface{} `json:"selected_attributes"`
}

type UpdateCartItemRequest struct {
	Quantity int `json:"quantity" validate:"required,gt=0"`
}
