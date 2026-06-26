package response

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

type SuccessResponse struct {
	Status string      `json:"status"` // Always "success"
	Data   interface{} `json:"data,omitempty"`
}

type ErrorResponse struct {
	Status  string `json:"status"` // Always "error"
	Message string `json:"message"`
}

// Success returns a standardized 200 OK wrapper
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, SuccessResponse{
		Status: "success",
		Data:   data,
	})
}

// Created returns a standardized 201 Created wrapper
func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, SuccessResponse{
		Status: "success",
		Data:   data,
	})
}

// Error returns a standardized error wrapper with a custom HTTP status code
func Error(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, ErrorResponse{
		Status:  "error",
		Message: message,
	})
}
