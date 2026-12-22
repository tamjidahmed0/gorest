package handler

import (
	"database/sql"
	"github.com/tamjidahmed0/gorest/internal/middleware"
	"net/http"
)

func Registerroutes(db *sql.DB) http.Handler {

	h := &Handler{DB: db}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", HealthCheck)
	mux.HandleFunc("GET /demo/get", h.getUser)
	mux.HandleFunc("POST /demo/seed-user", SeedTestUser(db))

	return middleware.Logger(mux)

}
