package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func SeedTestUser(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		uniq := time.Now().UnixNano()
		name := fmt.Sprintf("Test User %d", uniq%10000)
		email := fmt.Sprintf("test_%d@example.com", uniq)

		var id int64
		var createdAt time.Time

		err := db.QueryRowContext(ctx, `
			INSERT INTO users (name, email)
			VALUES ($1, $2)
			RETURNING id, created_at
		`, name, email).Scan(&id, &createdAt)

		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"error": "failed to insert test user: " + err.Error(),
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":         id,
			"name":       name,
			"email":      email,
			"created_at": createdAt,
		})
	}
}
