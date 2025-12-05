package models

type ProductAttribute struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Slug       string `json:"slug"`
	CategoryID int    `json:"category_id"`
	FilterType string `json:"filter_type"`
	IsRequired bool   `json:"is_required"`
}

type ProductAttributeValue struct {
	ID            int    `json:"id"`
	ProductID     int    `json:"product_id"`
	AttributeID   int    `json:"attribute_id"`
	AttributeName string `json:"attribute_name,omitempty"`
	AttributeSlug string `json:"attribute_slug,omitempty"`
	Value         string `json:"value"`
	DisplayOrder  int    `json:"display_order"`
}

type CreateAttributeRequest struct {
	Name       string `json:"name" validate:"required"`
	Slug       string `json:"slug" validate:"required"`
	CategoryID int    `json:"category_id" validate:"required"`
	FilterType string `json:"filter_type"`
	IsRequired bool   `json:"is_required"`
}
