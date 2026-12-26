package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/tamjidahmed0/gorest/internal/middleware"
)

func RegisterRoutes(h *Handler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	urlPrefix := "/api/v1"

	r.Use(middleware.Logger())

	public := r.Group(urlPrefix)
	public.Use(middleware.RequestId())

	{
		public.GET("/health", gin.WrapF(HealthCheck))
	}

	api := r.Group(urlPrefix)
	{
		api.GET("/demo/get", h.getUser)
		api.POST("/demo/seed-user", gin.WrapF(h.SeedTestUser))
		api.DELETE("/delete/:id", gin.WrapF(h.DeleteUser))
		api.PUT("/update/:id", gin.WrapF(h.UpdateUser))
		api.GET("/ws", gin.WrapF(h.HandleGroupChat))
	}

	return r
}
