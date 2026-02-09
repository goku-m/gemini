package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/goku-m/gemini/internal/model"
	"github.com/goku-m/gemini/internal/model/product"

	"github.com/google/uuid"

	"github.com/goku-m/gemini/internal/server"
	"github.com/goku-m/gemini/internal/service"
	"github.com/labstack/echo/v4"

	"github.com/goku-m/gemini/ui/pages"
)

type ProductHandler struct {
	Handler
	productService *service.ProductService
}

func NewProductHandler(s *server.Server, productService *service.ProductService) *ProductHandler {
	return &ProductHandler{
		Handler:        NewHandler(s),
		productService: productService,
	}
}

//PAGE HANDLERS

func (h *ProductHandler) GetProductPage(c echo.Context) error {
	if h.productService == nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "productService is nil")
	}

	query := &product.GetProductsQuery{}
	if err := c.Bind(query); err != nil {
		return err
	}

	products, err := h.productService.GetProducts(c, query)
	if err != nil {
		return err
	}

	// Map your domain users -> view model (keep templ clean & stable)
	view := make([]pages.ProductView, 0, len(products.Data))
	for _, t := range products.Data {

		desc := ""
		if t.Description != nil {
			desc = *t.Description
		}
		material := ""
		if t.Material != nil {
			material = *t.Material
		}
		origin := ""
		if t.Origin != nil {
			origin = *t.Origin
		}
		careNotes := ""
		if t.CareNotes != nil {
			careNotes = *t.CareNotes
		}
		images := string(t.Images)
		imageURL := extractPrimaryImageURL(t.Images)
		variantsJSON := formatVariantsJSON(t.Variants)
		categoryID := ""
		if t.CategoryID != nil {
			categoryID = t.CategoryID.String()
		}

		view = append(view, pages.ProductView{
			ID:          t.ID.String(),
			Name:        t.Name,
			Slug:        t.Slug,
			Description: desc,
			Material:    material,
			Origin:      origin,
			CareNotes:   careNotes,
			SortOrder:   t.SortOrder,
			CategoryID:  categoryID,
			Images:      images,
			ImageURL:    imageURL,
			Price:       formatPrice(t.PriceCents, t.Currency),
			VariantsJSON: variantsJSON,
			IsActive:    t.IsActive,
			IsFeatured:  t.IsFeatured,
		})
	}

	c.Response().Header().Set(echo.HeaderContentType, echo.MIMETextHTMLCharsetUTF8)
	return pages.Home(view).Render(c.Request().Context(), c.Response())
}

func (h *ProductHandler) CreateProductPage(c echo.Context) error {

	return pages.CreateProduct().Render(
		c.Request().Context(),
		c.Response(),
	)

}

func (h *ProductHandler) UpdateProductPage(c echo.Context) error {
	idParam := c.Param("id")
	fmt.Println(idParam)
	productID, err := uuid.Parse(idParam)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid product id")
	}

	t, err := h.productService.GetProductByID(c, productID) // you need this service method
	if err != nil {
		return err
	}

	desc := ""
	if t.Description != nil {
		desc = *t.Description
	}
	material := ""
	if t.Material != nil {
		material = *t.Material
	}
	origin := ""
	if t.Origin != nil {
		origin = *t.Origin
	}
	careNotes := ""
	if t.CareNotes != nil {
		careNotes = *t.CareNotes
	}
	images := string(t.Images)
	imageURL := extractPrimaryImageURL(t.Images)
	variantsJSON := formatVariantsJSON(t.Variants)
	categoryID := ""
	if t.CategoryID != nil {
		categoryID = t.CategoryID.String()
	}

	view := pages.ProductView{
		ID:          t.ID.String(),
		Name:        t.Name,
		Slug:        t.Slug,
		Description: desc,
		Material:    material,
		Origin:      origin,
		CareNotes:   careNotes,
		SortOrder:   t.SortOrder,
		CategoryID:  categoryID,
		Images:      images,
		ImageURL:    imageURL,
		Price:       "",
		VariantsJSON: variantsJSON,
		IsActive:    t.IsActive,
		IsFeatured:  t.IsFeatured,
	}

	return pages.EditProduct(view).Render(c.Request().Context(), c.Response())

}

func (h *ProductHandler) ViewProductPage(c echo.Context) error {
	idParam := c.Param("id")
	productID, err := uuid.Parse(idParam)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid product id")
	}

	item, err := h.productService.GetProductByID(c, productID)
	if err != nil {
		return err
	}

	desc := ""
	if item.Description != nil {
		desc = *item.Description
	}
	material := ""
	if item.Material != nil {
		material = *item.Material
	}
	origin := ""
	if item.Origin != nil {
		origin = *item.Origin
	}
	careNotes := ""
	if item.CareNotes != nil {
		careNotes = *item.CareNotes
	}
	imagesView, primaryURL := mapProductImages(item.Images)
	if len(imagesView) > 2 {
		imagesView = imagesView[:2]
	}

	variants := make([]pages.ProductVariantView, 0, len(item.Variants))
	for _, v := range item.Variants {
		name := "Variant"
		if v.VariantName != nil && *v.VariantName != "" {
			name = *v.VariantName
		}
		color := "-"
		if v.Color != nil && *v.Color != "" {
			color = *v.Color
		}
		size := "-"
		if v.Size != nil && *v.Size != "" {
			size = *v.Size
		}

		variants = append(variants, pages.ProductVariantView{
			VariantName:   name,
			Color:         color,
			Size:          size,
			StockQuantity: v.StockQuantity,
		})
	}

	stockQty := -1
	if len(variants) > 0 {
		stockQty = variants[0].StockQuantity
	}

	view := pages.ProductDetailView{
		ID:            item.ID.String(),
		Name:          item.Name,
		Description:   desc,
		Material:      material,
		Origin:        origin,
		CareNotes:     careNotes,
		Price:         formatPrice(item.PriceCents, item.Currency),
		ImageURL:      primaryURL,
		StockQuantity: stockQty,
		Images:        imagesView,
		Variants:      variants,
	}

	c.Response().Header().Set(echo.HeaderContentType, echo.MIMETextHTMLCharsetUTF8)
	return pages.ProductDetail(view).Render(c.Request().Context(), c.Response())
}

func (h *ProductHandler) CreateProduct(c echo.Context) error {
	// productID := middleware.GetProductID(c)

	name := c.FormValue("name")
	slug := c.FormValue("slug")
	description := c.FormValue("description")
	material := c.FormValue("material")
	origin := c.FormValue("origin")
	careNotes := c.FormValue("careNotes")
	imagesStr := c.FormValue("images")
	variantsStr := c.FormValue("variants")
	sortOrderStr := c.FormValue("sortOrder")
	isActiveStr := c.FormValue("isActive")
	isFeaturedStr := c.FormValue("isFeatured")
	categoryIDStr := c.FormValue("categoryId")

	if strings.TrimSpace(name) == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "name is required")
	}
	if strings.TrimSpace(slug) == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "slug is required")
	}

	payload := &product.CreateProductPayload{
		Name: name,
		Slug: slug,
	}

	if strings.TrimSpace(description) != "" {
		payload.Description = &description
	}
	if strings.TrimSpace(material) != "" {
		payload.Material = &material
	}
	if strings.TrimSpace(origin) != "" {
		payload.Origin = &origin
	}
	if strings.TrimSpace(careNotes) != "" {
		payload.CareNotes = &careNotes
	}
	if strings.TrimSpace(imagesStr) != "" {
		imagesRaw, err := parseJSONRaw(imagesStr)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid images JSON")
		}
		payload.Images = imagesRaw
	}
	if strings.TrimSpace(variantsStr) != "" {
		variants, err := parseVariantsJSON(variantsStr)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid variants JSON")
		}
		payload.Variants = variants
	}
	if strings.TrimSpace(sortOrderStr) != "" {
		if sortOrder, err := parsePositiveInt(sortOrderStr); err == nil {
			payload.SortOrder = &sortOrder
		} else {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid sortOrder")
		}
	}
	if isActiveStr != "" {
		if v, ok := parseBoolString(isActiveStr); ok {
			payload.IsActive = &v
		} else {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid isActive")
		}
	}
	if isFeaturedStr != "" {
		if v, ok := parseBoolString(isFeaturedStr); ok {
			payload.IsFeatured = &v
		} else {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid isFeatured")
		}
	}
	if strings.TrimSpace(categoryIDStr) != "" {
		categoryID, err := uuid.Parse(categoryIDStr)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid categoryId")
		}
		payload.CategoryID = &categoryID
	}

	if _, err := h.productService.CreateProduct(c, payload); err != nil {
		return err
	}

	// Redirect back to list (refresh)
	return c.Redirect(http.StatusSeeOther, "/")
}

func (h *ProductHandler) UpdateProduct(c echo.Context) error {

	idParam := c.Param("id")
	productID, err := uuid.Parse(idParam)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid product id")
	}

	// 2) Read form values
	name := strings.TrimSpace(c.FormValue("name"))
	slug := strings.TrimSpace(c.FormValue("slug"))
	description := strings.TrimSpace(c.FormValue("description"))
	material := strings.TrimSpace(c.FormValue("material"))
	origin := strings.TrimSpace(c.FormValue("origin"))
	careNotes := strings.TrimSpace(c.FormValue("careNotes"))
	imagesStr := strings.TrimSpace(c.FormValue("images"))
	variantsStr := strings.TrimSpace(c.FormValue("variants"))
	sortOrderStr := strings.TrimSpace(c.FormValue("sortOrder"))
	isActiveStr := strings.TrimSpace(c.FormValue("isActive"))
	isFeaturedStr := strings.TrimSpace(c.FormValue("isFeatured"))
	categoryIDStr := strings.TrimSpace(c.FormValue("categoryId"))

	// 3) Build payload (NOTE: pointer fields!)
	payload := &product.UpdateProductPayload{
		ID: productID,
	}

	if name != "" {
		payload.Name = &name
	}
	if slug != "" {
		payload.Slug = &slug
	}

	if description != "" {
		payload.Description = &description
	}

	if material != "" {
		payload.Material = &material
	}

	if origin != "" {
		payload.Origin = &origin
	}

	if careNotes != "" {
		payload.CareNotes = &careNotes
	}
	if imagesStr != "" {
		imagesRaw, err := parseJSONRaw(imagesStr)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid images JSON")
		}
		payload.Images = imagesRaw
	}
	if variantsStr != "" {
		variants, err := parseVariantsJSON(variantsStr)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid variants JSON")
		}
		payload.Variants = &variants
	}

	if sortOrderStr != "" {
		if sortOrder, err := parsePositiveInt(sortOrderStr); err == nil {
			payload.SortOrder = &sortOrder
		} else {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid sortOrder")
		}
	}

	if isActiveStr != "" {
		if v, ok := parseBoolString(isActiveStr); ok {
			payload.IsActive = &v
		} else {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid isActive")
		}
	}

	if isFeaturedStr != "" {
		if v, ok := parseBoolString(isFeaturedStr); ok {
			payload.IsFeatured = &v
		} else {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid isFeatured")
		}
	}

	if categoryIDStr != "" {
		categoryID, err := uuid.Parse(categoryIDStr)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid categoryId")
		}
		payload.CategoryID = &categoryID
	}

	// 4) Update
	if _, err := h.productService.UpdateProduct(c, payload); err != nil {
		return err
	}

	// 5) Redirect back (refresh)
	return c.Redirect(http.StatusSeeOther, "/")
}

func (h *ProductHandler) DeleteProduct(c echo.Context) error {
	// productID := middleware.GetProductID(c)
	id := c.FormValue("id")
	if id == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "missing id")
	}

	productID, err := uuid.Parse(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid id")
	}

	if err := h.productService.DeleteProduct(c, productID); err != nil {
		return err
	}

	return c.Redirect(http.StatusSeeOther, "/")
}

//API HANDLERS

func (h *ProductHandler) CreateProductAPI(c echo.Context) error {
	return Handle(
		h.Handler,
		func(c echo.Context, payload *product.CreateProductPayload) (*product.Product, error) {

			return h.productService.CreateProduct(c, payload)
		},
		http.StatusCreated,
		&product.CreateProductPayload{},
	)(c)
}

func (h *ProductHandler) GetProductByID(c echo.Context) error {
	return Handle(
		h.Handler,
		func(c echo.Context, payload *product.GetProductByIDPayload) (*product.PopulatedProduct, error) {

			return h.productService.GetProductByID(c, payload.ID)
		},
		http.StatusOK,
		&product.GetProductByIDPayload{},
	)(c)
}

func (h *ProductHandler) GetProducts(c echo.Context) error {
	return Handle(
		h.Handler,
		func(c echo.Context, query *product.GetProductsQuery) (*model.PaginatedResponse[product.PopulatedProduct], error) {
			//
			return h.productService.GetProducts(c, query)
		},
		http.StatusOK,
		&product.GetProductsQuery{},
	)(c)
}

func (h *ProductHandler) UpdateProductAPI(c echo.Context) error {
	return Handle(
		h.Handler,
		func(c echo.Context, payload *product.UpdateProductPayload) (*product.Product, error) {

			return h.productService.UpdateProduct(c, payload)
		},
		http.StatusOK,
		&product.UpdateProductPayload{},
	)(c)
}

func (h *ProductHandler) DeleteProductAPI(c echo.Context) error {
	return HandleNoContent(
		h.Handler,
		func(c echo.Context, payload *product.DeleteProductPayload) error {

			return h.productService.DeleteProduct(c, payload.ID)
		},
		http.StatusNoContent,
		&product.DeleteProductPayload{},
	)(c)
}

// ------------------------------------------------------------
// Product Variant API handlers

func (h *ProductHandler) CreateProductVariantAPI(c echo.Context) error {
	return Handle(
		h.Handler,
		func(c echo.Context, payload *product.CreateProductVariantPayload) (*product.ProductVariant, error) {
			return h.productService.CreateProductVariant(c, payload)
		},
		http.StatusCreated,
		&product.CreateProductVariantPayload{},
	)(c)
}

func (h *ProductHandler) GetProductVariantByID(c echo.Context) error {
	return Handle(
		h.Handler,
		func(c echo.Context, payload *product.GetProductByIDPayload) (*product.ProductVariant, error) {
			return h.productService.GetProductVariantByID(c, payload.ID)
		},
		http.StatusOK,
		&product.GetProductByIDPayload{},
	)(c)
}

func (h *ProductHandler) GetProductVariants(c echo.Context) error {
	return Handle(
		h.Handler,
		func(c echo.Context, query *product.GetProductVariantsQuery) (*model.PaginatedResponse[product.PopulatedProductVariant], error) {
			return h.productService.GetProductVariants(c, query)
		},
		http.StatusOK,
		&product.GetProductVariantsQuery{},
	)(c)
}

func (h *ProductHandler) UpdateProductVariantAPI(c echo.Context) error {
	return Handle(
		h.Handler,
		func(c echo.Context, payload *product.UpdateProductVariantPayload) (*product.ProductVariant, error) {
			return h.productService.UpdateProductVariant(c, payload)
		},
		http.StatusOK,
		&product.UpdateProductVariantPayload{},
	)(c)
}

func (h *ProductHandler) DeleteProductVariantAPI(c echo.Context) error {
	return HandleNoContent(
		h.Handler,
		func(c echo.Context, payload *product.DeleteProductPayload) error {
			return h.productService.DeleteProductVariant(c, payload.ID)
		},
		http.StatusNoContent,
		&product.DeleteProductPayload{},
	)(c)
}

func parseBoolString(value string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true":
		return true, true
	case "false":
		return false, true
	default:
		return false, false
	}
}

func parsePositiveInt(value string) (int, error) {
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0, err
	}
	if parsed < 0 {
		return 0, fmt.Errorf("value must be >= 0")
	}
	return parsed, nil
}

func parseJSONRaw(value string) (*json.RawMessage, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil, nil
	}

	var js interface{}
	if err := json.Unmarshal([]byte(trimmed), &js); err != nil {
		return nil, err
	}

	raw := json.RawMessage([]byte(trimmed))
	return &raw, nil
}

func formatPrice(priceCents *int, currency *string) string {
	if priceCents == nil || currency == nil || *currency == "" {
		return ""
	}
	return fmt.Sprintf("%s %.2f", *currency, float64(*priceCents)/100.0)
}

func parseVariantsJSON(value string) ([]product.CreateVariantPayload, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil, nil
	}

	var variants []product.CreateVariantPayload
	if err := json.Unmarshal([]byte(trimmed), &variants); err != nil {
		return nil, err
	}

	return variants, nil
}

func formatVariantsJSON(variants []product.ProductVariant) string {
	if len(variants) == 0 {
		return ""
	}
	data, err := json.Marshal(variants)
	if err != nil {
		return ""
	}
	return string(data)
}

type productImage struct {
	URL       string `json:"url"`
	Alt       string `json:"alt"`
	IsPrimary bool   `json:"is_primary"`
	SortOrder int    `json:"sort_order"`
}

func extractPrimaryImageURL(images json.RawMessage) string {
	if len(images) == 0 {
		return ""
	}

	var parsed []productImage
	if err := json.Unmarshal(images, &parsed); err != nil || len(parsed) == 0 {
		return ""
	}

	var firstURL string
	bestSort := 0
	hasSort := false

	for _, img := range parsed {
		if img.URL == "" {
			continue
		}
		if firstURL == "" {
			firstURL = img.URL
			bestSort = img.SortOrder
			hasSort = true
		}
		if img.IsPrimary {
			return img.URL
		}
		if !hasSort || img.SortOrder < bestSort {
			firstURL = img.URL
			bestSort = img.SortOrder
			hasSort = true
		}
	}

	return firstURL
}

func mapProductImages(images json.RawMessage) ([]pages.ProductImageView, string) {
	if len(images) == 0 {
		return nil, ""
	}

	var parsed []productImage
	if err := json.Unmarshal(images, &parsed); err != nil || len(parsed) == 0 {
		return nil, ""
	}

	filtered := make([]productImage, 0, len(parsed))
	for _, img := range parsed {
		if img.URL == "" {
			continue
		}
		filtered = append(filtered, img)
	}
	if len(filtered) == 0 {
		return nil, ""
	}

	primaryURL := extractPrimaryImageURL(images)
	sort.SliceStable(filtered, func(i, j int) bool {
		if primaryURL != "" {
			if filtered[i].URL == primaryURL && filtered[j].URL != primaryURL {
				return true
			}
			if filtered[j].URL == primaryURL && filtered[i].URL != primaryURL {
				return false
			}
		}
		return filtered[i].SortOrder < filtered[j].SortOrder
	})

	if primaryURL == "" {
		primaryURL = filtered[0].URL
	}

	view := make([]pages.ProductImageView, 0, len(filtered))
	for _, img := range filtered {
		alt := img.Alt
		if alt == "" {
			alt = "Product image"
		}
		view = append(view, pages.ProductImageView{
			URL:       img.URL,
			Alt:       alt,
			IsPrimary: img.IsPrimary,
		})
	}

	return view, primaryURL
}
