package product

import (
	"encoding/json"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type CreateProductPayload struct {
	CategoryID  *uuid.UUID `json:"categoryId" validate:"omitempty,uuid"`
	Name        string     `json:"name" validate:"required,min=1,max=255"`
	Slug        string     `json:"slug" validate:"required,min=1,max=255"`
	Description *string   `json:"description" validate:"omitempty,max=2000"`
	Material    *string   `json:"material" validate:"omitempty,max=255"`
	Origin      *string   `json:"origin" validate:"omitempty,max=255"`
	CareNotes   *string   `json:"careNotes" validate:"omitempty,max=2000"`
	Images      *json.RawMessage `json:"images"`
	SortOrder   *int      `json:"sortOrder" validate:"omitempty,min=0"`
	IsActive    *bool     `json:"isActive"`
	IsFeatured  *bool     `json:"isFeatured"`
	Variants    []CreateVariantPayload `json:"variants"`
}

func (p *CreateProductPayload) Validate() error {
	validate := validator.New()
	return validate.Struct(p)
}
// ------------------------------------------------------------

type UpdateProductPayload struct {
	ID          uuid.UUID  `param:"id" validate:"required,uuid"`
	CategoryID  *uuid.UUID `json:"categoryId" validate:"omitempty,uuid"`
	Name        *string   `json:"name" validate:"omitempty,min=1,max=255"`
	Slug        *string   `json:"slug" validate:"omitempty,min=1,max=255"`
	Description *string   `json:"description" validate:"omitempty,max=2000"`
	Material    *string   `json:"material" validate:"omitempty,max=255"`
	Origin      *string   `json:"origin" validate:"omitempty,max=255"`
	CareNotes   *string   `json:"careNotes" validate:"omitempty,max=2000"`
	Images      *json.RawMessage `json:"images"`
	SortOrder   *int      `json:"sortOrder" validate:"omitempty,min=0"`
	IsActive    *bool     `json:"isActive"`
	IsFeatured  *bool     `json:"isFeatured"`
	Variants    *[]CreateVariantPayload `json:"variants"`
}

func (p *UpdateProductPayload) Validate() error {
	validate := validator.New()
	return validate.Struct(p)
}

// ------------------------------------------------------------

type GetProductsQuery struct {
	Page       *int       `query:"page" validate:"omitempty,min=1"`
	Limit      *int       `query:"limit" validate:"omitempty,min=1,max=100"`
	Sort       *string    `query:"sort" validate:"omitempty,oneof=created_at updated_at name slug sort_order is_active is_featured"`
	Order      *string    `query:"order" validate:"omitempty,oneof=asc desc"`
	Search     *string    `query:"search" validate:"omitempty,min=1"`
	CategoryID *uuid.UUID `query:"categoryId" validate:"omitempty,uuid"`
	IsActive   *bool      `query:"isActive"`
	IsFeatured *bool      `query:"isFeatured"`
}

func (q *GetProductsQuery) Validate() error {
	validate := validator.New()

	if err := validate.Struct(q); err != nil {
		return err
	}

	// Set defaults for pagination
	if q.Page == nil {
		defaultPage := 1
		q.Page = &defaultPage
	}
	if q.Limit == nil {
		defaultLimit := 20
		q.Limit = &defaultLimit
	}
	if q.Sort == nil {
		defaultSort := "created_at"
		q.Sort = &defaultSort
	}
	if q.Order == nil {
		defaultOrder := "desc"
		q.Order = &defaultOrder
	}

	return nil
}

// ------------------------------------------------------------

type GetProductByIDPayload struct {
	ID uuid.UUID `param:"id" validate:"required,uuid"`
}

func (p *GetProductByIDPayload) Validate() error {
	validate := validator.New()
	return validate.Struct(p)
}

// ------------------------------------------------------------

type DeleteProductPayload struct {
	ID uuid.UUID `param:"id" validate:"required,uuid"`
}

func (p *DeleteProductPayload) Validate() error {
	validate := validator.New()
	return validate.Struct(p)
}

// ------------------------------------------------------------

type CreateProductVariantPayload struct {
	ProductID     uuid.UUID `json:"productId" validate:"required,uuid"`
	SKU           *string   `json:"sku" validate:"omitempty,max=255"`
	VariantName   *string   `json:"variantName" validate:"omitempty,max=255"`
	Color         *string   `json:"color" validate:"omitempty,max=255"`
	Size          *string   `json:"size" validate:"omitempty,max=255"`
	HandleType    *string   `json:"handleType" validate:"omitempty,max=255"`
	PriceCents    int       `json:"priceCents" validate:"required,min=0"`
	Currency      *string   `json:"currency" validate:"omitempty,len=3"`
	StockQuantity *int      `json:"stockQuantity" validate:"omitempty,min=0"`
	LowStockAt    *int      `json:"lowStockAt" validate:"omitempty,min=0"`
	IsActive      *bool     `json:"isActive"`
}

func (p *CreateProductVariantPayload) Validate() error {
	validate := validator.New()
	return validate.Struct(p)
}

// ------------------------------------------------------------

type CreateVariantPayload struct {
	SKU           *string `json:"sku" validate:"omitempty,max=255"`
	VariantName   *string `json:"variantName" validate:"omitempty,max=255"`
	Color         *string `json:"color" validate:"omitempty,max=255"`
	Size          *string `json:"size" validate:"omitempty,max=255"`
	HandleType    *string `json:"handleType" validate:"omitempty,max=255"`
	PriceCents    int     `json:"priceCents" validate:"required,min=0"`
	Currency      *string `json:"currency" validate:"omitempty,len=3"`
	StockQuantity *int    `json:"stockQuantity" validate:"omitempty,min=0"`
	LowStockAt    *int    `json:"lowStockAt" validate:"omitempty,min=0"`
	IsActive      *bool   `json:"isActive"`
}

func (p *CreateVariantPayload) Validate() error {
	validate := validator.New()
	return validate.Struct(p)
}

// ------------------------------------------------------------

type UpdateProductVariantPayload struct {
	ID            uuid.UUID `param:"id" validate:"required,uuid"`
	SKU           *string   `json:"sku" validate:"omitempty,max=255"`
	VariantName   *string   `json:"variantName" validate:"omitempty,max=255"`
	Color         *string   `json:"color" validate:"omitempty,max=255"`
	Size          *string   `json:"size" validate:"omitempty,max=255"`
	HandleType    *string   `json:"handleType" validate:"omitempty,max=255"`
	PriceCents    *int      `json:"priceCents" validate:"omitempty,min=0"`
	Currency      *string   `json:"currency" validate:"omitempty,len=3"`
	StockQuantity *int      `json:"stockQuantity" validate:"omitempty,min=0"`
	LowStockAt    *int      `json:"lowStockAt" validate:"omitempty,min=0"`
	IsActive      *bool     `json:"isActive"`
}

func (p *UpdateProductVariantPayload) Validate() error {
	validate := validator.New()
	return validate.Struct(p)
}

// ------------------------------------------------------------

type GetProductVariantsQuery struct {
	ProductID *uuid.UUID `query:"productId" validate:"omitempty,uuid"`
	IsActive  *bool      `query:"isActive"`
	Page      *int       `query:"page" validate:"omitempty,min=1"`
	Limit     *int       `query:"limit" validate:"omitempty,min=1,max=100"`
	Sort      *string    `query:"sort" validate:"omitempty,oneof=created_at updated_at price_cents stock_quantity"`
	Order     *string    `query:"order" validate:"omitempty,oneof=asc desc"`
}

func (q *GetProductVariantsQuery) Validate() error {
	validate := validator.New()

	if err := validate.Struct(q); err != nil {
		return err
	}

	if q.Page == nil {
		defaultPage := 1
		q.Page = &defaultPage
	}
	if q.Limit == nil {
		defaultLimit := 20
		q.Limit = &defaultLimit
	}
	if q.Sort == nil {
		defaultSort := "created_at"
		q.Sort = &defaultSort
	}
	if q.Order == nil {
		defaultOrder := "desc"
		q.Order = &defaultOrder
	}

	return nil
}
