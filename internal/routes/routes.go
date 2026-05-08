package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/ivomonti/go-saas-restaurant/internal/handler"
	"github.com/ivomonti/go-saas-restaurant/internal/middleware"
)

func RegisterRoutes(r *gin.Engine, menuHandler *handler.MenuHandler) {
	// Global routes (no tenant context)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Tenant-scoped routes
	api := r.Group("/api/:tenant_id")
	api.Use(middleware.TenantMiddleware())
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})
		api.GET("/menu/full", menuHandler.GetFullMenu)
	}
}
