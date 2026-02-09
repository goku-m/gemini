package handler

import (
	"github.com/goku-m/gemini/internal/server"
	"github.com/goku-m/gemini/internal/service"
)

type Handlers struct {
	Health  *HealthHandler
	OpenAPI *OpenAPIHandler
	Product    *ProductHandler
	Auth    *AuthHandler
}

func NewHandlers(s *server.Server, services *service.Services) *Handlers {
	return &Handlers{
		Health:  NewHealthHandler(s),
		OpenAPI: NewOpenAPIHandler(s),
		Product:    NewProductHandler(s, services.Product),
		Auth:    NewAuthHandler(s),
	}
}
