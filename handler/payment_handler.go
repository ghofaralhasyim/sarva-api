package handler

import (
	"net/http"
	"sarvaapi/service"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	paymentService *service.PaymentService
}

func NewPaymentHandler(paymentService *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{paymentService: paymentService}
}

func (h *PaymentHandler) XenditCallback(c *gin.Context) {
	// Verify webhook token
	// callbackToken := c.GetHeader("X-CALLBACK-TOKEN")
	// In production, verify this token properly

	var payload service.XenditCallbackPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}

	if err := h.paymentService.ProcessXenditCallback(payload.ID, payload.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Callback processed successfully"})
}
