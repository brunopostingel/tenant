package contact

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
	g.POST("/contacts", c.Create)
	g.GET("/contacts", c.FindAll)
	g.GET("/contacts/:id", c.FindOne)
	g.PUT("/contacts/:id", c.Update)
	g.DELETE("/contacts/:id", c.Delete)
}

type CreateContactRequest struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
}

type UpdateContactRequest struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
}

// Create godoc
// @Summary Create new contact
// @Tags Contact
// @Accept json
// @Produce json
// @Param request body CreateContactRequest true "Create Contact Request"
// @Success 201 {object} Contact
// @Security BearerAuth
// @Router /contacts [post]
func (c *Controller) Create(ctx *gin.Context) {
	dbInterface, _ := ctx.Get("db_instance")
	db := dbInterface.(*gorm.DB)
	var req CreateContactRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
		return
	}

	contact := &Contact{
		Name:  req.Name,
		Phone: req.Phone,
		Email: req.Email,
	}

	if err := c.service.Create(db, contact); err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, contact)
}

// FindAll godoc
// @Summary Get all contacts
// @Tags Contact
// @Produce json
// @Success 200 {array} Contact
// @Security BearerAuth
// @Router /contacts [get]
func (c *Controller) FindAll(ctx *gin.Context) {
	dbInterface, _ := ctx.Get("db_instance")
	db := dbInterface.(*gorm.DB)
	contacts, err := c.service.FindAll(db)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, contacts)
}

// FindOne godoc
// @Summary Get contact by ID
// @Tags Contact
// @Param id path string true "Contact ID"
// @Produce json
// @Success 200 {object} Contact
// @Security BearerAuth
// @Router /contacts/{id} [get]
func (c *Controller) FindOne(ctx *gin.Context) {
	dbInterface, _ := ctx.Get("db_instance")
	db := dbInterface.(*gorm.DB)
	id := ctx.Param("id")
	contact, err := c.service.FindByID(db, id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, map[string]string{"error": "Contact not found"})
		return
	}
	ctx.JSON(http.StatusOK, contact)
}

// Update godoc
// @Summary Update contact
// @Tags Contact
// @Accept json
// @Produce json
// @Param id path string true "Contact ID"
// @Param request body UpdateContactRequest true "Update Contact Request"
// @Success 200 {object} Contact
// @Security BearerAuth
// @Router /contacts/{id} [put]
func (c *Controller) Update(ctx *gin.Context) {
	dbInterface, _ := ctx.Get("db_instance")
	db := dbInterface.(*gorm.DB)
	id := ctx.Param("id")
	var req UpdateContactRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
		return
	}

	contact, err := c.service.FindByID(db, id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, map[string]string{"error": "Contact not found"})
		return
	}

	contact.Name = req.Name
	contact.Phone = req.Phone
	contact.Email = req.Email

	if err := c.service.Update(db, contact); err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, contact)
}

// Delete godoc
// @Summary Delete contact
// @Tags Contact
// @Param id path string true "Contact ID"
// @Success 204
// @Security BearerAuth
// @Router /contacts/{id} [delete]
func (c *Controller) Delete(ctx *gin.Context) {
	dbInterface, _ := ctx.Get("db_instance")
	db := dbInterface.(*gorm.DB)
	id := ctx.Param("id")
	if err := c.service.Delete(db, id); err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusNoContent, nil)
}
