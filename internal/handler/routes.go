package handler

import (
	"github.com/tamjidahmed0/gorest/internal/middleware"
	"net/http"
)

func RegisterRoutes(h *Handler) http.Handler {

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", HealthCheck)
	mux.HandleFunc("GET /demo/get", h.getUser)
	mux.HandleFunc("POST /demo/seed-user", h.SeedTestUser)
	mux.HandleFunc("DELETE /delete/{id}", h.DeleteUser)
	mux.HandleFunc("PUT /update/{id}", h.UpdateUser)

	return middleware.Logger(mux)

}
