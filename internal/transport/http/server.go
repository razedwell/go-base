package http

import (
	"net/http"

	"github.com/razedwell/go-base/internal/transport/http/middleware"
)

type RouteRegistrar interface {
	RegisterRoutes(mux *http.ServeMux)
}

func NewServer(
	addr string,
	registrars ...RouteRegistrar,
) *http.Server {
	mux := http.NewServeMux()

	for _, r := range registrars {
		r.RegisterRoutes(mux)
	}

	handler := middleware.Logging(mux)

	return &http.Server{
		Addr:    addr,
		Handler: handler,
	}
}
