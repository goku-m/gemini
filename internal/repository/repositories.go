package repository

import "github.com/goku-m/gemini/internal/server"

type Repositories struct {
	Product *ProductRepository
}

func NewRepositories(s *server.Server) *Repositories {
	return &Repositories{
		Product: NewProductRepository(s),
	}
}
