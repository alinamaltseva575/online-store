package models

import (
	"time"
)

type Product struct {
	ID           int                     `json:"id"`
	Name         string                  `json:"name"`
	Slug         string                  `json:"slug"`
	Description  string                  `json:"description"`
	Price        float64                 `json:"price"`
	CategoryID   int                     `json:"category_id"`
	CategoryName string                  `json:"category_name,omitempty"`
	Stock        int                     `json:"stock"`
	MainImageURL string                  `json:"main_image_url"`
	IsActive     bool                    `json:"is_active"`
	Attributes   []ProductAttributeValue `json:"attributes,omitempty"`
	CreatedAt    time.Time               `json:"created_at"`
	UpdatedAt    time.Time               `json:"updated_at"`
}

type CreateProductRequest struct {
	Name         string            `json:"name" validate:"required"`
	Slug         string            `json:"slug" validate:"required"`
	Description  string            `json:"description" validate:"required"`
	Price        float64           `json:"price" validate:"required,gt=0"`
	CategoryID   int               `json:"category_id" validate:"required"`
	Stock        int               `json:"stock" validate:"gte=0"`
	MainImageURL string            `json:"main_image_url"`
	Attributes   map[string]string `json:"attributes"` // {"size": "XL", "color": "Красный"}
}

type UpdateProductRequest struct {
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	Price        float64           `json:"price" validate:"gt=0"`
	Stock        int               `json:"stock" validate:"gte=0"`
	MainImageURL string            `json:"main_image_url"`
	IsActive     *bool             `json:"is_active"`
	Attributes   map[string]string `json:"attributes"`
}
