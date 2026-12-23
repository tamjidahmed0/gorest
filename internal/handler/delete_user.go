package handler

import (
	"encoding/json"
	"net/http"
)




func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request) {

	id := r.PathValue("id")

	res, err := h.DB.ExecContext(r.Context(), "DELETE FROM users WHERE id = $1", id)
	if err != nil {
		http.Error(w, "failed to delete user", http.StatusInternalServerError)
		return
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		http.Error(w, "failed to check affected rows", http.StatusInternalServerError)
		return
	}

	if rowsAffected == 0 {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(map[string]any{
		"deleted": true,
		"id":      id,
	})


}
