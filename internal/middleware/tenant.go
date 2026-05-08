package middleware

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/ivomonti/go-saas-restaurant/internal/database"
	"github.com/ivomonti/go-saas-restaurant/pkg/response"
)

func TenantMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID, err := strconv.Atoi(c.Param("tenant_id"))
		if err != nil || tenantID <= 0 {
			response.Error(c, http.StatusBadRequest, "INVALID_TENANT_ID", "tenant id inválido")
			c.Abort()
			return
		}

		tenant, err := database.GetTenantManager().GetTenant(tenantID)
		if err != nil || !tenant.Active {
			response.Error(c, http.StatusNotFound, "TENANT_NOT_FOUND", "tenant no encontrado")
			c.Abort()
			return
		}

		c.Set("tenant_id", tenant.ID)
		c.Set("tenant_name", tenant.Name)
		c.Set("tenant_db_name", tenant.DBName)
		c.Next()
	}
}
