package spies

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Request struct {
	Tag  string `json:"tag"`
	Info struct {
		Data string `json:"data"`
	} `json:"info"`
}

type Service interface {
	DoSomething(tag string, data string) error
}

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) HandleRequest(c *gin.Context) {
	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request",
		})
		return
	}

	err := h.service.DoSomething(req.Tag, req.Info.Data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "success",
	})
}
