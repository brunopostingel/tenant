package http

import (
	"github.com/gin-gonic/gin"

	"github.com/frankillin/accessra-api-go/internal/delivery/http/role"
)

// RegisterRoutes sets up all grouped routes following the "/sistema/api/{module}" pattern
func RegisterRoutes(
	api *gin.RouterGroup,
	roleHandler *role.Handler,
) {
	// Register module handlers here
	roleHandler.RegisterRoutes(api)
}
