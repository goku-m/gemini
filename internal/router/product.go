package router

import (
	"github.com/goku-m/gemini/internal/handler"
	"github.com/goku-m/gemini/internal/middleware"
	"github.com/labstack/echo/v4"
)

func registerProductRoutes(r *echo.Group, h *handler.ProductHandler, auth *middleware.AuthMiddleware) {
	// Product operations
	products := r.Group("/products")
	products.Use(auth.RequireAuthIP)

	// Collection operations
	// products.POST("/create", h.CreateProduct)
	products.GET("", h.GetProducts)
	// products.POST("/delete", h.DeleteProduct)
	// products.POST("/update/:id", h.UpdateProduct)

	// Individual product operations
	// dynamicProduct := products.Group("/:id")
	// dynamicProduct.GET("", h.GetProductByID)
	// dynamicProduct.PATCH("", h.UpdateProduct)
	// dynamicProduct.DELETE("", h.DeleteProduct)

}
