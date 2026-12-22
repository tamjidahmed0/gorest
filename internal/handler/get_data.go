package handler

import (
	"encoding/json"
	"net/http"
	"time"
)

type usersList struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

// func (h *Handler)  getUser(db *sql.DB) http.HandlerFunc {

func (h *Handler) getUser(w http.ResponseWriter, r *http.Request) {

	rows, err := h.DB.Query("SELECT id, name, email, created_at FROM users")

	if err != nil {
		http.Error(w, "something wrong from querry", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	users := []usersList{}

	for rows.Next() {
		var u usersList
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt); err != nil {
			http.Error(w, "rows.error", http.StatusInternalServerError)
			return
		}

		users = append(users, u)

	}

	if err := rows.Err(); err != nil {
		http.Error(w, "rows.error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	_ = json.NewEncoder(w).Encode(users)

}

// }
