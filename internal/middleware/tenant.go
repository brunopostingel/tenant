package middleware

import (
	"log/slog"
	"net/http"

	"github.com/frankillin/accessra-api-go/internal/config"
	"github.com/frankillin/accessra-api-go/internal/constants"
	"github.com/frankillin/accessra-api-go/internal/db"
	"github.com/frankillin/accessra-api-go/internal/modules/tenant"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

func TenantResolver(tenantService *tenant.Service, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tenantID string

		// 1. Try to get Tenant ID from JWT Token (if authenticated)
		// Assuming gin-jwt puts "user" or "claims" in context. Let's try "user" first as before
		userTokenObj, ok := c.Get("user")
		if ok {
			if userToken, ok := userTokenObj.(*jwt.Token); ok && userToken != nil {
				claims, ok := userToken.Claims.(jwt.MapClaims)
				if ok {
					if tid, ok := claims["tenant_id"].(string); ok {
						tenantID = tid
					}
				}
			}
		}

		// 2. Fallback to Header (if not found in token)
		if tenantID == "" {
			tenantID = c.GetHeader("X-Tenant-ID")
		}

		if tenantID == "" {
			// If still empty, skip (public route or misconfigured)
			c.Next()
			return
		}

		t, err := tenantService.FindByID(tenantID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid Tenant ID"})
			return
		}

		// Check Server Association
		if t.Server == nil {
			slog.Error("Tenant has no assigned server", "tenant", t.Name)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Tenant Configuration Error"})
			return
		}

		// Get Connection for this Tenant's specific Database Server
		cm := db.GetConnectionManager()
		conn, err := cm.GetInternalDB(cfg, t.Server.DBConfig)
		if err != nil {
			slog.Error("Failed to connect to tenant database", "tenant", t.Name, "error", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Database Connection Failed"})
			return
		}

		// Set Context
		c.Set(constants.TenantContextKey, t.Schema)

		// Inject Scoped DB Session
		scopedConn := conn.Session(&gorm.Session{
			PrepareStmt: true,
			QueryFields: true,
		}).Exec("SET search_path TO " + t.Schema + ", public")

		c.Set("db_instance", scopedConn)

		c.Next()
	}
}
