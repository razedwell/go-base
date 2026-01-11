package auth

import (
	"encoding/json"
	"net/http"

	authsvc "github.com/razedwell/go-base/internal/service/auth"
)

type Handler struct {
	service *authsvc.Service
}

func NewHandler(s *authsvc.Service) *Handler {
	return &Handler{s}
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	token, err := h.service.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"token": token})
}
