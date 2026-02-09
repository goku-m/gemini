package router

import (
	"github.com/goku-m/gemini/internal/handler"
	"github.com/goku-m/gemini/internal/middleware"

	"github.com/labstack/echo/v4"
)

func registerPagesRoutes(r *echo.Echo, h *handler.Handlers, auth *middleware.AuthMiddleware) {

	// r.Use(auth.RequireAuthIP)

	r.GET("/", h.Product.GetProductPage)
	// r.GET("/create", h.Product.CreateProductPage)
	r.GET("/products/:id", h.Product.ViewProductPage)
	// r.GET("/update/:id", h.Product.UpdateProductPage)
}
