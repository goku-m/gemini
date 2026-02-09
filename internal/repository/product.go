package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/goku-m/gemini/internal/errs"
	"github.com/goku-m/gemini/internal/model"
	"github.com/goku-m/gemini/internal/model/product"
	"github.com/goku-m/gemini/internal/server"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type ProductRepository struct {
	server *server.Server
}

func NewProductRepository(server *server.Server) *ProductRepository {
	return &ProductRepository{server: server}
}

func (r *ProductRepository) CreateProduct(ctx context.Context, payload *product.CreateProductPayload) (*product.Product, error) {
	tx, err := r.server.DB.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	productStmt := `
		INSERT INTO
			products (
				category_id,
				name,
				slug,
				description,
				material,
				origin,
				care_notes,
				images,
				sort_order,
				is_active,
				is_featured
							)
		VALUES
			(
				@category_id,
				@name,
				@slug,
				@description,
				@material,
				@origin,
				@care_notes,
				@images,
				@sort_order,
				@is_active,
				@is_featured
				
			)
		RETURNING
		*
	`
	sortOrder := 0
	if payload.SortOrder != nil {
		sortOrder = *payload.SortOrder
	}

	isActive := true
	if payload.IsActive != nil {
		isActive = *payload.IsActive
	}

	isFeatured := false
	if payload.IsFeatured != nil {
		isFeatured = *payload.IsFeatured
	}

	images := []byte("[]")
	if payload.Images != nil {
		images = *payload.Images
	}

	rows, err := tx.Query(ctx, productStmt, pgx.NamedArgs{
		"category_id": payload.CategoryID,
		"name":        payload.Name,
		"slug":        payload.Slug,
		"description": payload.Description,
		"material":    payload.Material,
		"origin":      payload.Origin,
		"care_notes":  payload.CareNotes,
		"images":      images,
		"sort_order":  sortOrder,
		"is_active":   isActive,
		"is_featured": isFeatured,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to execute create product query for name=%s: %w", payload.Name, err)
	}

	productItem, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[product.Product])
	if err != nil {
		return nil, fmt.Errorf("failed to collect row from table:products for name=%s: %w", payload.Name, err)
	}

	var variants []product.CreateVariantPayload
	if len(payload.Variants) == 0 {
		variants = []product.CreateVariantPayload{
			{
				VariantName: ptr("Default"),
				PriceCents:  0,
			},
		}
	} else {
		variants = payload.Variants
	}

	for _, v := range variants {
		if _, err := r.insertVariant(ctx, tx, productItem.ID, v); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit create product name=%s: %w", payload.Name, err)
	}

	return &productItem, nil
}

func (r *ProductRepository) GetProductByID(ctx context.Context, productID uuid.UUID) (*product.PopulatedProduct, error) {
	stmt := `
	SELECT
		u.*,
		pv.price_cents,
		pv.currency
	FROM
		products u
	LEFT JOIN LATERAL (
		SELECT
			v.price_cents,
			v.currency
		FROM
			product_variants v
		WHERE
			v.product_id = u.id
			AND v.is_active = TRUE
		ORDER BY
			v.price_cents ASC,
			v.id ASC
		LIMIT 1
	) pv ON TRUE
	WHERE
		u.id=@id
`

	rows, err := r.server.DB.Pool.Query(ctx, stmt, pgx.NamedArgs{
		"id": productID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to execute get product by id query for product_id=%s: %w", productID.String(), err)
	}

	productItem, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[product.PopulatedProduct])
	if err != nil {
		return nil, fmt.Errorf("failed to collect row from table:products for  product_id=%s: %w", productID.String(), err)
	}

	variantMap, err := r.getVariantsByProductIDs(ctx, []uuid.UUID{productID})
	if err != nil {
		return nil, err
	}

	populated := productItem
	if v, ok := variantMap[productID]; ok {
		populated.Variants = v
	}

	return &populated, nil
}

func (r *ProductRepository) CheckProductExists(ctx context.Context, productID uuid.UUID) (*product.Product, error) {
	stmt := `
		SELECT
			*
		FROM
			products
		WHERE
			id=@id
	`

	rows, err := r.server.DB.Pool.Query(ctx, stmt, pgx.NamedArgs{
		"id": productID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to check if product exists for product_id=%s: %w", productID.String(), err)
	}

	productItem, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[product.Product])
	if err != nil {
		return nil, fmt.Errorf("failed to collect row from table:products for product_id=%s: %w", productID.String(), err)
	}

	return &productItem, nil
}

func (r *ProductRepository) GetProducts(
	ctx context.Context,
	query *product.GetProductsQuery,
) (*model.PaginatedResponse[product.PopulatedProduct], error) {

	stmt := `
	SELECT
		t.*,
		pv.price_cents,
		pv.currency
	FROM
		products t
	LEFT JOIN LATERAL (
		SELECT
			v.price_cents,
			v.currency
		FROM
			product_variants v
		WHERE
			v.product_id = t.id
			AND v.is_active = TRUE
		ORDER BY
			v.price_cents ASC,
			v.id ASC
		LIMIT 1
	) pv ON TRUE
	`

	args := pgx.NamedArgs{}
	conditions := []string{}

	if query != nil {
		if query.CategoryID != nil {
			conditions = append(conditions, "t.category_id = @category_id")
			args["category_id"] = *query.CategoryID
		}

		if query.IsActive != nil {
			conditions = append(conditions, "t.is_active = @is_active")
			args["is_active"] = *query.IsActive
		}

		if query.IsFeatured != nil {
			conditions = append(conditions, "t.is_featured = @is_featured")
			args["is_featured"] = *query.IsFeatured
		}

		if query.Search != nil {
			conditions = append(conditions, "(t.name ILIKE @search OR t.slug ILIKE @search OR t.description ILIKE @search OR t.material ILIKE @search OR t.origin ILIKE @search)")
			args["search"] = "%" + *query.Search + "%"
		}
	}

	if len(conditions) > 0 {
		stmt += " WHERE " + strings.Join(conditions, " AND ")
	}

	// ----- count query -----
	countStmt := "SELECT COUNT(*) FROM products t"
	if len(conditions) > 0 {
		countStmt += " WHERE " + strings.Join(conditions, " AND ")
	}

	// If server/DB/Pool can be nil in your wiring, you may also want to guard here:
	// if r == nil || r.server == nil || r.server.DB == nil || r.server.DB.Pool == nil { ... }

	var total int
	err := r.server.DB.Pool.QueryRow(ctx, countStmt, args).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to get total count for products: %w", err)
	}

	// You don't need GROUP BY for "SELECT t.*" from a single table.
	// But keeping your intent: remove it to avoid unnecessary work.
	// stmt += " GROUP BY t.id"

	// ----- safe defaults for pagination -----
	page := 1
	limit := 10
	if query != nil {
		if query.Page != nil && *query.Page > 0 {
			page = *query.Page
		}
		if query.Limit != nil && *query.Limit > 0 {
			limit = *query.Limit
		}
	}

	// ----- safe sorting (whitelist to prevent SQL injection) -----
	sortCol := "created_at"
	orderDesc := true

	allowedSort := map[string]bool{
		"created_at": true,
		"name":       true,
		"slug":       true,
		"sort_order": true,
		"is_active":  true,
		"is_featured": true,
		"updated_at": true,
	}

	if query != nil && query.Sort != nil && allowedSort[*query.Sort] {
		sortCol = *query.Sort
	}

	if query != nil && query.Order != nil {
		if strings.EqualFold(*query.Order, "asc") {
			orderDesc = false
		} else if strings.EqualFold(*query.Order, "desc") {
			orderDesc = true
		}
	}

	stmt += " ORDER BY t." + sortCol
	if orderDesc {
		stmt += " DESC"
	} else {
		stmt += " ASC"
	}

	// ----- pagination -----
	stmt += " LIMIT @limit OFFSET @offset"
	args["limit"] = limit
	args["offset"] = (page - 1) * limit

	rows, err := r.server.DB.Pool.Query(ctx, stmt, args)
	if err != nil {
		return nil, fmt.Errorf("failed to execute get products query: %w", err)
	}
	defer rows.Close()

	products, err := pgx.CollectRows(rows, pgx.RowToStructByName[product.PopulatedProduct])
	if err != nil {
		// NOTE: CollectRows typically returns nil error with empty slice if no rows,
		// but keeping your fallback logic is fine.
		if errors.Is(err, pgx.ErrNoRows) {
			return &model.PaginatedResponse[product.PopulatedProduct]{
				Data:       []product.PopulatedProduct{},
				Page:       page,
				Limit:      limit,
				Total:      0,
				TotalPages: 0,
			}, nil
		}
		return nil, fmt.Errorf("failed to collect rows from table:products: %w", err)
	}

	productIDs := make([]uuid.UUID, 0, len(products))
	for _, p := range products {
		productIDs = append(productIDs, p.ID)
	}
	variantMap, err := r.getVariantsByProductIDs(ctx, productIDs)
	if err != nil {
		return nil, err
	}
	for i := range products {
		if v, ok := variantMap[products[i].ID]; ok {
			products[i].Variants = v
		}
	}

	return &model.PaginatedResponse[product.PopulatedProduct]{
		Data:       products,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: (total + limit - 1) / limit,
	}, nil
}

func (r *ProductRepository) UpdateProduct(ctx context.Context, payload *product.UpdateProductPayload) (*product.Product, error) {
	tx, err := r.server.DB.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	stmt := "UPDATE products SET "
	args := pgx.NamedArgs{
		"product_id": payload.ID,
	}
	setClauses := []string{}

	if payload.CategoryID != nil {
		setClauses = append(setClauses, "category_id = @category_id")
		args["category_id"] = *payload.CategoryID
	}

	if payload.Name != nil {
		setClauses = append(setClauses, "name = @name")
		args["name"] = *payload.Name
	}

	if payload.Slug != nil {
		setClauses = append(setClauses, "slug = @slug")
		args["slug"] = *payload.Slug
	}

	if payload.Description != nil {
		setClauses = append(setClauses, "description = @description")
		args["description"] = *payload.Description
	}

	if payload.Material != nil {
		setClauses = append(setClauses, "material = @material")
		args["material"] = *payload.Material
	}

	if payload.Origin != nil {
		setClauses = append(setClauses, "origin = @origin")
		args["origin"] = *payload.Origin
	}

	if payload.CareNotes != nil {
		setClauses = append(setClauses, "care_notes = @care_notes")
		args["care_notes"] = *payload.CareNotes
	}

	if payload.Images != nil {
		setClauses = append(setClauses, "images = @images")
		args["images"] = *payload.Images
	}

	if payload.SortOrder != nil {
		setClauses = append(setClauses, "sort_order = @sort_order")
		args["sort_order"] = *payload.SortOrder
	}

	if payload.IsActive != nil {
		setClauses = append(setClauses, "is_active = @is_active")
		args["is_active"] = *payload.IsActive
	}

	if payload.IsFeatured != nil {
		setClauses = append(setClauses, "is_featured = @is_featured")
		args["is_featured"] = *payload.IsFeatured
	}

	if len(setClauses) == 0 && payload.Variants == nil {
		return nil, errs.NewBadRequestError("no fields to update", false, nil, nil, nil)
	}

	if len(setClauses) > 0 {
		setClauses = append(setClauses, "updated_at = @updated_at")
		args["updated_at"] = time.Now()

		stmt += strings.Join(setClauses, ", ")
		stmt += " WHERE id = @product_id  RETURNING *"
	}

	var updatedProduct product.Product
	if len(setClauses) > 0 {
		rows, err := tx.Query(ctx, stmt, args)
		if err != nil {
			return nil, fmt.Errorf("failed to execute query: %w", err)
		}

		updatedProduct, err = pgx.CollectOneRow(rows, pgx.RowToStructByName[product.Product])
		if err != nil {
			return nil, fmt.Errorf("failed to collect row from table:products: %w", err)
		}
	} else {
		existing, err := r.GetProductByID(ctx, payload.ID)
		if err != nil {
			return nil, err
		}
		updatedProduct = existing.Product
	}

	if payload.Variants != nil {
		if err := r.replaceVariants(ctx, tx, payload.ID, *payload.Variants); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit update product id=%s: %w", payload.ID.String(), err)
	}

	return &updatedProduct, nil
}

func (r *ProductRepository) DeleteProduct(ctx context.Context, productID uuid.UUID) error {
	tx, err := r.server.DB.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	_, err = tx.Exec(ctx, `DELETE FROM product_variants WHERE product_id=@product_id`, pgx.NamedArgs{
		"product_id": productID,
	})
	if err != nil {
		return fmt.Errorf("failed to execute query: %w", err)
	}

	result, err := tx.Exec(ctx, `
		DELETE FROM products
		WHERE
			id=@product_id
	`, pgx.NamedArgs{
		"product_id": productID,
	})
	if err != nil {
		return fmt.Errorf("failed to execute query: %w", err)
	}

	if result.RowsAffected() == 0 {
		code := "TODO_NOT_FOUND"
		return errs.NewNotFoundError("product not found", false, &code)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit delete product id=%s: %w", productID.String(), err)
	}

	return nil
}

func (r *ProductRepository) CreateProductVariant(ctx context.Context, payload *product.CreateProductVariantPayload) (*product.ProductVariant, error) {
	stmt := `
		INSERT INTO
			product_variants (
				product_id,
				sku,
				variant_name,
				color,
				size,
				handle_type,
				price_cents,
				currency,
				stock_quantity,
				low_stock_at,
				is_active
			)
		VALUES
			(
				@product_id,
				@sku,
				@variant_name,
				@color,
				@size,
				@handle_type,
				@price_cents,
				@currency,
				@stock_quantity,
				@low_stock_at,
				@is_active
			)
		RETURNING
		*
	`

	currency := "GHS"
	if payload.Currency != nil && *payload.Currency != "" {
		currency = *payload.Currency
	}

	stockQuantity := 0
	if payload.StockQuantity != nil {
		stockQuantity = *payload.StockQuantity
	}

	lowStockAt := 3
	if payload.LowStockAt != nil {
		lowStockAt = *payload.LowStockAt
	}

	isActive := true
	if payload.IsActive != nil {
		isActive = *payload.IsActive
	}

	rows, err := r.server.DB.Pool.Query(ctx, stmt, pgx.NamedArgs{
		"product_id":     payload.ProductID,
		"sku":            payload.SKU,
		"variant_name":   payload.VariantName,
		"color":          payload.Color,
		"size":           payload.Size,
		"handle_type":    payload.HandleType,
		"price_cents":    payload.PriceCents,
		"currency":       currency,
		"stock_quantity": stockQuantity,
		"low_stock_at":   lowStockAt,
		"is_active":      isActive,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to execute create product variant query for product_id=%s: %w", payload.ProductID.String(), err)
	}

	variantItem, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[product.ProductVariant])
	if err != nil {
		return nil, fmt.Errorf("failed to collect row from table:product_variants for product_id=%s: %w", payload.ProductID.String(), err)
	}

	return &variantItem, nil
}

func (r *ProductRepository) GetProductVariantByID(ctx context.Context, variantID uuid.UUID) (*product.ProductVariant, error) {
	stmt := `
		SELECT
			*
		FROM
			product_variants
		WHERE
			id=@id
	`

	rows, err := r.server.DB.Pool.Query(ctx, stmt, pgx.NamedArgs{
		"id": variantID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to execute get product variant by id query for variant_id=%s: %w", variantID.String(), err)
	}

	variantItem, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[product.ProductVariant])
	if err != nil {
		return nil, fmt.Errorf("failed to collect row from table:product_variants for variant_id=%s: %w", variantID.String(), err)
	}

	return &variantItem, nil
}

func (r *ProductRepository) GetProductVariants(
	ctx context.Context,
	query *product.GetProductVariantsQuery,
) (*model.PaginatedResponse[product.PopulatedProductVariant], error) {
	stmt := `
	SELECT
		v.*
	FROM
		product_variants v
	`

	args := pgx.NamedArgs{}
	conditions := []string{}

	if query != nil {
		if query.ProductID != nil {
			conditions = append(conditions, "v.product_id = @product_id")
			args["product_id"] = *query.ProductID
		}
		if query.IsActive != nil {
			conditions = append(conditions, "v.is_active = @is_active")
			args["is_active"] = *query.IsActive
		}
	}

	if len(conditions) > 0 {
		stmt += " WHERE " + strings.Join(conditions, " AND ")
	}

	countStmt := "SELECT COUNT(*) FROM product_variants v"
	if len(conditions) > 0 {
		countStmt += " WHERE " + strings.Join(conditions, " AND ")
	}

	var total int
	err := r.server.DB.Pool.QueryRow(ctx, countStmt, args).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to get total count for product variants: %w", err)
	}

	page := 1
	limit := 10
	if query != nil {
		if query.Page != nil && *query.Page > 0 {
			page = *query.Page
		}
		if query.Limit != nil && *query.Limit > 0 {
			limit = *query.Limit
		}
	}

	sortCol := "created_at"
	orderDesc := true
	allowedSort := map[string]bool{
		"created_at":    true,
		"updated_at":    true,
		"price_cents":   true,
		"stock_quantity": true,
	}

	if query != nil && query.Sort != nil && allowedSort[*query.Sort] {
		sortCol = *query.Sort
	}

	if query != nil && query.Order != nil {
		if strings.EqualFold(*query.Order, "asc") {
			orderDesc = false
		} else if strings.EqualFold(*query.Order, "desc") {
			orderDesc = true
		}
	}

	stmt += " ORDER BY v." + sortCol
	if orderDesc {
		stmt += " DESC"
	} else {
		stmt += " ASC"
	}

	stmt += " LIMIT @limit OFFSET @offset"
	args["limit"] = limit
	args["offset"] = (page - 1) * limit

	rows, err := r.server.DB.Pool.Query(ctx, stmt, args)
	if err != nil {
		return nil, fmt.Errorf("failed to execute get product variants query: %w", err)
	}
	defer rows.Close()

	variants, err := pgx.CollectRows(rows, pgx.RowToStructByName[product.PopulatedProductVariant])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &model.PaginatedResponse[product.PopulatedProductVariant]{
				Data:       []product.PopulatedProductVariant{},
				Page:       page,
				Limit:      limit,
				Total:      0,
				TotalPages: 0,
			}, nil
		}
		return nil, fmt.Errorf("failed to collect rows from table:product_variants: %w", err)
	}

	return &model.PaginatedResponse[product.PopulatedProductVariant]{
		Data:       variants,
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: (total + limit - 1) / limit,
	}, nil
}

func (r *ProductRepository) UpdateProductVariant(ctx context.Context, payload *product.UpdateProductVariantPayload) (*product.ProductVariant, error) {
	stmt := "UPDATE product_variants SET "
	args := pgx.NamedArgs{
		"variant_id": payload.ID,
	}
	setClauses := []string{}

	if payload.SKU != nil {
		setClauses = append(setClauses, "sku = @sku")
		args["sku"] = *payload.SKU
	}
	if payload.VariantName != nil {
		setClauses = append(setClauses, "variant_name = @variant_name")
		args["variant_name"] = *payload.VariantName
	}
	if payload.Color != nil {
		setClauses = append(setClauses, "color = @color")
		args["color"] = *payload.Color
	}
	if payload.Size != nil {
		setClauses = append(setClauses, "size = @size")
		args["size"] = *payload.Size
	}
	if payload.HandleType != nil {
		setClauses = append(setClauses, "handle_type = @handle_type")
		args["handle_type"] = *payload.HandleType
	}
	if payload.PriceCents != nil {
		setClauses = append(setClauses, "price_cents = @price_cents")
		args["price_cents"] = *payload.PriceCents
	}
	if payload.Currency != nil {
		setClauses = append(setClauses, "currency = @currency")
		args["currency"] = *payload.Currency
	}
	if payload.StockQuantity != nil {
		setClauses = append(setClauses, "stock_quantity = @stock_quantity")
		args["stock_quantity"] = *payload.StockQuantity
	}
	if payload.LowStockAt != nil {
		setClauses = append(setClauses, "low_stock_at = @low_stock_at")
		args["low_stock_at"] = *payload.LowStockAt
	}
	if payload.IsActive != nil {
		setClauses = append(setClauses, "is_active = @is_active")
		args["is_active"] = *payload.IsActive
	}

	if len(setClauses) == 0 {
		return nil, errs.NewBadRequestError("no fields to update", false, nil, nil, nil)
	}

	setClauses = append(setClauses, "updated_at = @updated_at")
	args["updated_at"] = time.Now()

	stmt += strings.Join(setClauses, ", ")
	stmt += " WHERE id = @variant_id RETURNING *"

	rows, err := r.server.DB.Pool.Query(ctx, stmt, args)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	updatedVariant, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[product.ProductVariant])
	if err != nil {
		return nil, fmt.Errorf("failed to collect row from table:product_variants: %w", err)
	}

	return &updatedVariant, nil
}

func (r *ProductRepository) DeleteProductVariant(ctx context.Context, variantID uuid.UUID) error {
	stmt := `
		DELETE FROM product_variants
		WHERE
			id=@variant_id
	`

	result, err := r.server.DB.Pool.Exec(ctx, stmt, pgx.NamedArgs{
		"variant_id": variantID,
	})
	if err != nil {
		return fmt.Errorf("failed to execute query: %w", err)
	}

	if result.RowsAffected() == 0 {
		code := "PRODUCT_VARIANT_NOT_FOUND"
		return errs.NewNotFoundError("product variant not found", false, &code)
	}

	return nil
}

func (r *ProductRepository) insertVariant(ctx context.Context, tx pgx.Tx, productID uuid.UUID, v product.CreateVariantPayload) (*product.ProductVariant, error) {
	variantStmt := `
		INSERT INTO product_variants (
			product_id,
			sku,
			variant_name,
			color,
			size,
			handle_type,
			price_cents,
			currency,
			stock_quantity,
			low_stock_at,
			is_active
		)
		VALUES (
			@product_id,
			@sku,
			@variant_name,
			@color,
			@size,
			@handle_type,
			@price_cents,
			@currency,
			@stock_quantity,
			@low_stock_at,
			@is_active
		)
		RETURNING *
	`

	currency := "GHS"
	if v.Currency != nil && *v.Currency != "" {
		currency = *v.Currency
	}

	stockQty := 0
	if v.StockQuantity != nil {
		stockQty = *v.StockQuantity
	}

	lowStockAt := 3
	if v.LowStockAt != nil {
		lowStockAt = *v.LowStockAt
	}

	variantActive := true
	if v.IsActive != nil {
		variantActive = *v.IsActive
	}

	vRows, err := tx.Query(ctx, variantStmt, pgx.NamedArgs{
		"product_id":     productID,
		"sku":            v.SKU,
		"variant_name":   v.VariantName,
		"color":          v.Color,
		"size":           v.Size,
		"handle_type":    v.HandleType,
		"price_cents":    v.PriceCents,
		"currency":       currency,
		"stock_quantity": stockQty,
		"low_stock_at":   lowStockAt,
		"is_active":      variantActive,
	})
	if err != nil {
		return nil, fmt.Errorf("insert variant for product_id=%s: %w", productID.String(), err)
	}

	variantItem, err := pgx.CollectOneRow(vRows, pgx.RowToStructByName[product.ProductVariant])
	if err != nil {
		return nil, fmt.Errorf("collect variant for product_id=%s: %w", productID.String(), err)
	}

	return &variantItem, nil
}

func (r *ProductRepository) replaceVariants(ctx context.Context, tx pgx.Tx, productID uuid.UUID, variants []product.CreateVariantPayload) error {
	_, err := tx.Exec(ctx, `DELETE FROM product_variants WHERE product_id=@product_id`, pgx.NamedArgs{
		"product_id": productID,
	})
	if err != nil {
		return fmt.Errorf("delete variants for product_id=%s: %w", productID.String(), err)
	}

	if len(variants) == 0 {
		variants = []product.CreateVariantPayload{
			{
				VariantName: ptr("Default"),
				PriceCents:  0,
			},
		}
	}

	for _, v := range variants {
		if _, err := r.insertVariant(ctx, tx, productID, v); err != nil {
			return err
		}
	}

	return nil
}

func (r *ProductRepository) getVariantsByProductIDs(ctx context.Context, productIDs []uuid.UUID) (map[uuid.UUID][]product.ProductVariant, error) {
	if len(productIDs) == 0 {
		return map[uuid.UUID][]product.ProductVariant{}, nil
	}

	stmt := `
		SELECT
			*
		FROM
			product_variants
		WHERE
			product_id = ANY(@product_ids)
		ORDER BY
			product_id, price_cents ASC, id ASC
	`

	rows, err := r.server.DB.Pool.Query(ctx, stmt, pgx.NamedArgs{
		"product_ids": productIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query variants: %w", err)
	}
	defer rows.Close()

	variants, err := pgx.CollectRows(rows, pgx.RowToStructByName[product.ProductVariant])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return map[uuid.UUID][]product.ProductVariant{}, nil
		}
		return nil, fmt.Errorf("failed to collect rows from table:product_variants: %w", err)
	}

	result := make(map[uuid.UUID][]product.ProductVariant, len(productIDs))
	for _, v := range variants {
		result[v.ProductID] = append(result[v.ProductID], v)
	}

	return result, nil
}

func ptr(s string) *string { return &s }
