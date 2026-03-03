package privilege

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Controller struct {
	service *Service
}

func NewController(service *Service) *Controller {
	return &Controller{service: service}
}

func (c *Controller) RegisterRoutes(g *gin.RouterGroup) {
	group := g.Group("/user-privilege-matrix")
	group.POST("", c.Create)
	group.GET("", c.FindAll)
	group.GET("/:roleId/:resourceId", c.FindOne)
	group.PUT("/:roleId/:resourceId", c.Update)
	group.DELETE("/:roleId/:resourceId", c.Delete)
}

// Create godoc
// @Summary Create privilege matrix
// @Tags Privilege
// @Accept json
// @Produce json
// @Param request body CreatePrivilegeRequest true "Create Request"
// @Success 201 {object} UserPrivilegeMatrix
// @Security BearerAuth
// @Router /user-privilege-matrix [post]
func (c *Controller) Create(ctx *gin.Context) {
	dbInterface, _ := ctx.Get("db_instance")
	db := dbInterface.(*gorm.DB)
	var req CreatePrivilegeRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
		return
	}

	matrix, err := c.service.Create(db, req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, matrix)
}

// FindAll godoc
// @Summary Get all privilege matrices
// @Tags Privilege
// @Produce json
// @Success 200 {array} UserPrivilegeMatrix
// @Security BearerAuth
// @Router /user-privilege-matrix [get]
func (c *Controller) FindAll(ctx *gin.Context) {
	dbInterface, _ := ctx.Get("db_instance")
	db := dbInterface.(*gorm.DB)
	matrices, err := c.service.FindAll(db)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, matrices)
}

// FindOne godoc
// @Summary Get privilege matrix by Role and Resource
// @Tags Privilege
// @Param roleId path string true "Role ID"
// @Param resourceId path string true "Resource ID"
// @Produce json
// @Success 200 {object} UserPrivilegeMatrix
// @Security BearerAuth
// @Router /user-privilege-matrix/{roleId}/{resourceId} [get]
func (c *Controller) FindOne(ctx *gin.Context) {
	dbInterface, _ := ctx.Get("db_instance")
	db := dbInterface.(*gorm.DB)
	roleID := ctx.Param("roleId")
	resourceID := ctx.Param("resourceId")

	matrix, err := c.service.FindOne(db, roleID, resourceID)
	if err != nil {
		ctx.JSON(http.StatusNotFound, map[string]string{"error": "Matrix not found"})
		return
	}
	ctx.JSON(http.StatusOK, matrix)
}

// Update godoc
// @Summary Update privilege matrix
// @Tags Privilege
// @Accept json
// @Produce json
// @Param roleId path string true "Role ID"
// @Param resourceId path string true "Resource ID"
// @Param request body UpdatePrivilegeRequest true "Update Request"
// @Success 200 {object} UserPrivilegeMatrix
// @Security BearerAuth
// @Router /user-privilege-matrix/{roleId}/{resourceId} [put]
func (c *Controller) Update(ctx *gin.Context) {
	dbInterface, _ := ctx.Get("db_instance")
	db := dbInterface.(*gorm.DB)
	roleID := ctx.Param("roleId")
	resourceID := ctx.Param("resourceId")

	var req UpdatePrivilegeRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
		return
	}

	matrix, err := c.service.Update(db, roleID, resourceID, req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, matrix)
}

// Delete godoc
// @Summary Delete privilege matrix
// @Tags Privilege
// @Param roleId path string true "Role ID"
// @Param resourceId path string true "Resource ID"
// @Success 204
// @Security BearerAuth
// @Router /user-privilege-matrix/{roleId}/{resourceId} [delete]
func (c *Controller) Delete(ctx *gin.Context) {
	dbInterface, _ := ctx.Get("db_instance")
	db := dbInterface.(*gorm.DB)
	roleID := ctx.Param("roleId")
	resourceID := ctx.Param("resourceId")

	if err := c.service.Delete(db, roleID, resourceID); err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusNoContent, nil)
}
