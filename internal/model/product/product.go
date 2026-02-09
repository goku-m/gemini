package product

import (
	"encoding/json"

	"github.com/goku-m/gemini/internal/model"
	"github.com/google/uuid"
)

type Product struct {
	model.Base
	CategoryID *uuid.UUID `json:"categoryId" db:"category_id"`
	Name       string     `json:"name" db:"name"`
	Slug       string     `json:"slug" db:"slug"`
	Description *string   `json:"description" db:"description"`
	Material    *string   `json:"material" db:"material"`
	Origin      *string   `json:"origin" db:"origin"`
	CareNotes   *string   `json:"careNotes" db:"care_notes"`
	Images      json.RawMessage `json:"images" db:"images"`
	SortOrder   int        `json:"sortOrder" db:"sort_order"`
	IsActive    bool       `json:"isActive" db:"is_active"`
	IsFeatured  bool       `json:"isFeatured" db:"is_featured"`
}

type PopulatedProduct struct {
	Product
	PriceCents *int    `json:"priceCents" db:"price_cents"`
	Currency   *string `json:"currency" db:"currency"`
	Variants   []ProductVariant `json:"variants" db:"-"`
}

type ProductVariant struct {
	model.Base
	ProductID     uuid.UUID `json:"productId" db:"product_id"`
	SKU           *string   `json:"sku" db:"sku"`
	VariantName   *string   `json:"variantName" db:"variant_name"`
	Color         *string   `json:"color" db:"color"`
	Size          *string   `json:"size" db:"size"`
	HandleType    *string   `json:"handleType" db:"handle_type"`
	PriceCents    int       `json:"priceCents" db:"price_cents"`
	Currency      string    `json:"currency" db:"currency"`
	StockQuantity int       `json:"stockQuantity" db:"stock_quantity"`
	LowStockAt    int       `json:"lowStockAt" db:"low_stock_at"`
	IsActive      bool      `json:"isActive" db:"is_active"`
}

type PopulatedProductVariant struct {
	ProductVariant
}
