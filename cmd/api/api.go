package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/gundamdouble00/social/cmd/config"
)

type APIServer struct {
	config config.Config
}

func NewServer(cfg config.Config) *APIServer {
	return &APIServer{
		config: cfg,
	}
}

func (a *APIServer) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/v1/health", a.healthCheckHandler)
	return r
}
