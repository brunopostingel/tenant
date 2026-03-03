package message

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Controller struct {
	service *Service
}

func NewController(service *Service) *Controller {
	return &Controller{service: service}
}

func (c *Controller) RegisterRoutes(g *gin.RouterGroup) {
	g.POST("/messages", c.Create)
	g.GET("/messages", c.FindAll)
	g.GET("/messages/:id", c.FindOne)
	g.PUT("/messages/:id", c.Update)
	g.DELETE("/messages/:id", c.Delete)
}

type CreateMessageRequest struct {
	ContactID string `json:"contact_id"`
	Content   string `json:"content"`
	Direction string `json:"direction"`
}

type UpdateMessageRequest struct {
	Content   string `json:"content"`
	Direction string `json:"direction"`
}

// Create godoc
// @Summary Create new message
// @Tags Message
// @Accept json
// @Produce json
// @Param request body CreateMessageRequest true "Create Message Request"
// @Success 201 {object} Message
// @Security BearerAuth
// @Router /messages [post]
func (c *Controller) Create(ctx *gin.Context) {
	dbInterface, _ := ctx.Get("db_instance")
	db := dbInterface.(*gorm.DB)
	var req CreateMessageRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
		return
	}

	contactID, err := uuid.Parse(req.ContactID)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid Contact ID"})
		return
	}

	message := &Message{
		ContactID: contactID,
		Content:   req.Content,
		Direction: req.Direction,
		SentAt:    time.Now(),
	}

	if err := c.service.Create(db, message); err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, message)
}

// FindAll godoc
// @Summary Get all messages
// @Tags Message
// @Produce json
// @Success 200 {array} Message
// @Security BearerAuth
// @Router /messages [get]
func (c *Controller) FindAll(ctx *gin.Context) {
	dbInterface, _ := ctx.Get("db_instance")
	db := dbInterface.(*gorm.DB)
	messages, err := c.service.FindAll(db)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, messages)
}

// FindOne godoc
// @Summary Get message by ID
// @Tags Message
// @Param id path string true "Message ID"
// @Produce json
// @Success 200 {object} Message
// @Security BearerAuth
// @Router /messages/{id} [get]
func (c *Controller) FindOne(ctx *gin.Context) {
	dbInterface, _ := ctx.Get("db_instance")
	db := dbInterface.(*gorm.DB)
	id := ctx.Param("id")
	message, err := c.service.FindByID(db, id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, map[string]string{"error": "Message not found"})
		return
	}
	ctx.JSON(http.StatusOK, message)
}

// Update godoc
// @Summary Update message
// @Tags Message
// @Accept json
// @Produce json
// @Param id path string true "Message ID"
// @Param request body UpdateMessageRequest true "Update Message Request"
// @Success 200 {object} Message
// @Security BearerAuth
// @Router /messages/{id} [put]
func (c *Controller) Update(ctx *gin.Context) {
	dbInterface, _ := ctx.Get("db_instance")
	db := dbInterface.(*gorm.DB)
	id := ctx.Param("id")
	var req UpdateMessageRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
		return
	}

	message, err := c.service.FindByID(db, id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, map[string]string{"error": "Message not found"})
		return
	}

	message.Content = req.Content
	message.Direction = req.Direction

	if err := c.service.Update(db, message); err != nil {
		ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, message)
}

// Delete godoc
// @Summary Delete message
// @Tags Message
// @Param id path string true "Message ID"
// @Success 204
// @Security BearerAuth
// @Router /messages/{id} [delete]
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
