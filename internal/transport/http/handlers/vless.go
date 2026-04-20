package handlers

import (
	"happman/internal/service"

	"github.com/gin-gonic/gin"
)

type VlessHandler struct {
	service *service.VlessService
}

func NewVlessHandler(s *service.VlessService) *VlessHandler {
	return &VlessHandler{service: s}
}

func (h *VlessHandler) Create(c *gin.Context) {
	client, err := h.service.Create()
	if err != nil {
		c.JSON(500, err)
		return
	}
	c.JSON(200, client)
}

func (h *VlessHandler) List(c *gin.Context) {
	data, err := h.service.List()
	if err != nil {
		c.JSON(500, err)
		return
	}
	c.JSON(200, data)
}
