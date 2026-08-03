package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code      string         `json:"code"`
	Message   string         `json:"message"`
	RequestID string         `json:"request_id,omitempty"`
	Details   map[string]any `json:"details,omitempty"`
}

func JSON(c *gin.Context, status int, payload any) {
	c.JSON(status, payload)
}

func Error(c *gin.Context, status int, code, message string, details map[string]any) {
	requestID, _ := c.Get("request_id")
	id, _ := requestID.(string)
	c.AbortWithStatusJSON(status, ErrorBody{Error: ErrorDetail{
		Code:      code,
		Message:   message,
		RequestID: id,
		Details:   details,
	}})
}

func Internal(c *gin.Context) {
	Error(c, http.StatusInternalServerError, "internal_error", "Ocorreu um erro interno.", nil)
}
