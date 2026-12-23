package handler

import (
	"encoding/json"
	"net/http"
)

type user struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {

	idstr := r.PathValue("id")

	var req user

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid json", http.StatusInternalServerError)
		return
	}

	res, err := h.DB.ExecContext(r.Context(), "UPDATE users SET name = $1, email = $2 WHERE id = $3", req.Name, req.Email, idstr)

	if err != nil {
		http.Error(w, "Something went worng", http.StatusInternalServerError)
		return
	}

	rowAffected, err := res.RowsAffected()
	if err != nil {
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}

	if rowAffected == 0 {
		http.Error(w, "user not found", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"updated": true,
		"id":      idstr,
	})

}
