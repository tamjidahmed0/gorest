package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type usersList struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func (h *Handler) getUser(c *gin.Context) {
	rows, err := h.DB.QueryContext(c.Request.Context(), "SELECT id, name, email, created_at FROM users")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "something wrong from querry"})
		return
	}
	defer rows.Close()

	users := make([]usersList, 0)

	for rows.Next() {
		var u usersList
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "rows.error"})
			return
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "rows.error"})
		return
	}

	c.JSON(http.StatusOK, users)
}
