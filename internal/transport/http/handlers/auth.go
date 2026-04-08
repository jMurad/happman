package handlers

import (
	"happman/internal/service"
	"happman/internal/transport/http/dto"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service *service.AuthService
}

func NewAuthHandler(s *service.AuthService) *AuthHandler {
	return &AuthHandler{service: s}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.CreateUserRequest

	// parse JSON
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "invalid json"})
		return
	}

	// валидация
	if err := dto.Validate.Struct(req); err != nil {
		c.JSON(400, gin.H{"error": dto.FormatValidationError(err)})
		return
	}

	token, err := h.service.Login(req.Username, req.Password)
	if err != nil {
		c.JSON(401, gin.H{"error": "invalid credentials"})
		return
	}

	c.JSON(200, gin.H{"token": token})
}
