package handler

import (
	"github.com/goku-m/gemini/internal/server"
)

type AuthHandler struct {
	Handler
}

func NewAuthHandler(s *server.Server) *AuthHandler {
	return &AuthHandler{
		Handler: NewHandler(s),
	}
}
