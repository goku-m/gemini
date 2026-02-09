package service

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	//"github.com/goku-m/gemini/internal/lib/aws"
	"github.com/goku-m/gemini/internal/middleware"
	"github.com/goku-m/gemini/internal/model"
	"github.com/goku-m/gemini/internal/model/product"
	"github.com/goku-m/gemini/internal/repository"
	"github.com/goku-m/gemini/internal/server"
)

type ProductService struct {
	server   *server.Server
	productRepo *repository.ProductRepository
}

func NewProductService(server *server.Server, productRepo *repository.ProductRepository,
) *ProductService {
	return &ProductService{
		server:   server,
		productRepo: productRepo,
	}
}

func (s *ProductService) CreateProduct(ctx echo.Context, payload *product.CreateProductPayload) (*product.Product, error) {
	logger := middleware.GetLogger(ctx)

	// Validate parent product exists and belongs to product (if provided)

	productItem, err := s.productRepo.CreateProduct(ctx.Request().Context(), payload)
	if err != nil {
		logger.Error().Err(err).Msg("failed to create product")
		return nil, err
	}

	// Business event log
	eventLogger := middleware.GetLogger(ctx)
	eventLogger.Info().
		Str("event", "product_created").
		Str("product_id", productItem.ID.String()).
		Str("name", productItem.Name).
		Str("slug", productItem.Slug).
		Msg("Product created successfully")

	return productItem, nil
}

func (s *ProductService) GetProductByID(ctx echo.Context, productID uuid.UUID) (*product.PopulatedProduct, error) {
	logger := middleware.GetLogger(ctx)

	productItem, err := s.productRepo.GetProductByID(ctx.Request().Context(), productID)
	if err != nil {
		logger.Error().Err(err).Msg("failed to fetch product by ID")
		return nil, err
	}

	return productItem, nil
}

func (s *ProductService) GetProducts(ctx echo.Context, query *product.GetProductsQuery) (*model.PaginatedResponse[product.PopulatedProduct], error) {
	logger := middleware.GetLogger(ctx)

	result, err := s.productRepo.GetProducts(ctx.Request().Context(), query)
	if err != nil {
		logger.Error().Err(err).Msg("failed to fetch products")
		return nil, err
	}

	return result, nil
}

func (s *ProductService) UpdateProduct(ctx echo.Context, payload *product.UpdateProductPayload) (*product.Product, error) {
	logger := middleware.GetLogger(ctx)

	updatedProduct, err := s.productRepo.UpdateProduct(ctx.Request().Context(), payload)
	if err != nil {
		logger.Error().Err(err).Msg("failed to update product")
		return nil, err
	}

	// Business event log
	eventLogger := middleware.GetLogger(ctx)
	eventLogger.Info().
		Str("event", "product_updated").
		Str("product_id", updatedProduct.ID.String()).
		Str("name", updatedProduct.Name).
		Str("slug", updatedProduct.Slug).
		Msg("Product updated successfully")

	return updatedProduct, nil
}

func (s *ProductService) DeleteProduct(ctx echo.Context, productID uuid.UUID) error {
	logger := middleware.GetLogger(ctx)

	err := s.productRepo.DeleteProduct(ctx.Request().Context(), productID)
	if err != nil {
		logger.Error().Err(err).Msg("failed to delete product")
		return err
	}

	// Business event log
	eventLogger := middleware.GetLogger(ctx)
	eventLogger.Info().
		Str("event", "product_deleted").
		Str("product_id", productID.String()).
		Msg("Product deleted successfully")

	return nil
}

func (s *ProductService) CreateProductVariant(ctx echo.Context, payload *product.CreateProductVariantPayload) (*product.ProductVariant, error) {
	logger := middleware.GetLogger(ctx)

	variantItem, err := s.productRepo.CreateProductVariant(ctx.Request().Context(), payload)
	if err != nil {
		logger.Error().Err(err).Msg("failed to create product variant")
		return nil, err
	}

	eventLogger := middleware.GetLogger(ctx)
	eventLogger.Info().
		Str("event", "product_variant_created").
		Str("variant_id", variantItem.ID.String()).
		Str("product_id", variantItem.ProductID.String()).
		Msg("Product variant created successfully")

	return variantItem, nil
}

func (s *ProductService) GetProductVariantByID(ctx echo.Context, variantID uuid.UUID) (*product.ProductVariant, error) {
	logger := middleware.GetLogger(ctx)

	variantItem, err := s.productRepo.GetProductVariantByID(ctx.Request().Context(), variantID)
	if err != nil {
		logger.Error().Err(err).Msg("failed to fetch product variant by ID")
		return nil, err
	}

	return variantItem, nil
}

func (s *ProductService) GetProductVariants(ctx echo.Context, query *product.GetProductVariantsQuery) (*model.PaginatedResponse[product.PopulatedProductVariant], error) {
	logger := middleware.GetLogger(ctx)

	result, err := s.productRepo.GetProductVariants(ctx.Request().Context(), query)
	if err != nil {
		logger.Error().Err(err).Msg("failed to fetch product variants")
		return nil, err
	}

	return result, nil
}

func (s *ProductService) UpdateProductVariant(ctx echo.Context, payload *product.UpdateProductVariantPayload) (*product.ProductVariant, error) {
	logger := middleware.GetLogger(ctx)

	updatedVariant, err := s.productRepo.UpdateProductVariant(ctx.Request().Context(), payload)
	if err != nil {
		logger.Error().Err(err).Msg("failed to update product variant")
		return nil, err
	}

	eventLogger := middleware.GetLogger(ctx)
	eventLogger.Info().
		Str("event", "product_variant_updated").
		Str("variant_id", updatedVariant.ID.String()).
		Str("product_id", updatedVariant.ProductID.String()).
		Msg("Product variant updated successfully")

	return updatedVariant, nil
}

func (s *ProductService) DeleteProductVariant(ctx echo.Context, variantID uuid.UUID) error {
	logger := middleware.GetLogger(ctx)

	err := s.productRepo.DeleteProductVariant(ctx.Request().Context(), variantID)
	if err != nil {
		logger.Error().Err(err).Msg("failed to delete product variant")
		return err
	}

	eventLogger := middleware.GetLogger(ctx)
	eventLogger.Info().
		Str("event", "product_variant_deleted").
		Str("variant_id", variantID.String()).
		Msg("Product variant deleted successfully")

	return nil
}
