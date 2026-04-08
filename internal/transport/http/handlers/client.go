package handlers

import (
	"happman/internal/service"

	"github.com/gin-gonic/gin"
)

type ClientHandler struct {
	service *service.ClientService
}

func NewClientHandler(s *service.ClientService) *ClientHandler {
	return &ClientHandler{service: s}
}

func (h *ClientHandler) Create(c *gin.Context) {
	client, err := h.service.Create()
	if err != nil {
		c.JSON(500, err)
		return
	}
	c.JSON(200, client)
}

func (h *ClientHandler) List(c *gin.Context) {
	data, err := h.service.List()
	if err != nil {
		c.JSON(500, err)
		return
	}
	c.JSON(200, data)
}
