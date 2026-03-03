package role

import (
	"context"
	"net/http"

	"github.com/frankillin/accessra-api-go/internal/application/role"
	"github.com/frankillin/accessra-api-go/internal/constants"
	"github.com/frankillin/accessra-api-go/pkg/response"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	useCase role.UseCase
}

func NewHandler(useCase role.UseCase) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) RegisterRoutes(g *gin.RouterGroup) {
	rolesGroup := g.Group("/roles")
	rolesGroup.POST("", h.Create)
	rolesGroup.GET("", h.FindAll)
}

// Create godoc
// @Summary Create new role
// @Tags Role
// @Accept json
// @Produce json
// @Param request body CreateRoleRequest true "Create Role Request"
// @Success 201 {object} response.APIResponse{data=domainRole.Role}
// @Security BearerAuth
// @Router /sistema/api/roles [post]
func (h *Handler) Create(ctx *gin.Context) {
	db, ok := ctx.Get("db_instance")
	if !ok {
		response.Error(ctx, http.StatusInternalServerError, "INTERNAL_ERROR", "Database connection missing in context")
		return
	}

	// Create a context that carries the DB instance
	reqCtx := context.WithValue(ctx.Request.Context(), constants.DBInstanceKey, db.(*gorm.DB))

	var req CreateRoleRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.Error(ctx, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request format")
		return
	}

	res, err := h.useCase.CreateRole(reqCtx, req.Name)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "OPERATION_FAILED", err.Error())
		return
	}

	response.Success(ctx, http.StatusCreated, res)
}

// FindAll godoc
// @Summary Get all roles
// @Tags Role
// @Produce json
// @Success 200 {object} response.APIResponse{data=[]domainRole.Role}
// @Security BearerAuth
// @Router /sistema/api/roles [get]
func (h *Handler) FindAll(ctx *gin.Context) {
	db, ok := ctx.Get("db_instance")
	if !ok {
		response.Error(ctx, http.StatusInternalServerError, "INTERNAL_ERROR", "Database connection missing in context")
		return
	}

	reqCtx := context.WithValue(ctx.Request.Context(), constants.DBInstanceKey, db.(*gorm.DB))

	roles, err := h.useCase.FindAll(reqCtx)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, "OPERATION_FAILED", err.Error())
		return
	}
	response.Success(ctx, http.StatusOK, roles)
}
