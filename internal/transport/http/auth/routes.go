package auth

import (
	"net/http"

	authsvc "github.com/razedwell/go-base/internal/service/auth"
)

type AuthRoutes struct {
	handler *Handler
}

func NewAuthRoutes(service *authsvc.Service) *AuthRoutes {
	return &AuthRoutes{
		handler: NewHandler(service),
	}
}

func (a *AuthRoutes) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/auth/login", a.handler.Login)
}
