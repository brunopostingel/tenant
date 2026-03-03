package response

import (
	"github.com/gin-gonic/gin"
)

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Error   *APIError   `json:"error"`
}

type APIError struct {
	CodeMessage string `json:"code_message"`
	Message     string `json:"message"`
}

// Success sends a standardized success response
func Success(c *gin.Context, statusCode int, data interface{}) {
	c.JSON(statusCode, APIResponse{
		Success: true,
		Data:    data,
		Error:   nil,
	})
}

// Error sends a standardized error response
func Error(c *gin.Context, statusCode int, codeMessage, message string) {
	c.JSON(statusCode, APIResponse{
		Success: false,
		Data:    nil,
		Error: &APIError{
			CodeMessage: codeMessage,
			Message:     message,
		},
	})
}
