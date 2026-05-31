package handler

import (
	"net/http"
	"sarvaapi/repository"

	"github.com/gin-gonic/gin"
)

type ExtraOptionHandler struct {
	extraRepo *repository.ExtraOptionRepository
}

func NewExtraOptionHandler(extraRepo *repository.ExtraOptionRepository) *ExtraOptionHandler {
	return &ExtraOptionHandler{extraRepo: extraRepo}
}

func (h *ExtraOptionHandler) GetAllExtraOptions(c *gin.Context) {
	extras, err := h.extraRepo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch extra options"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": extras})
}
