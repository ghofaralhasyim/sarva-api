package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"sarvaapi/service"
)

type ForgotPasswordHandler struct {
	svc *service.ForgotPasswordService
}

func NewForgotPasswordHandler(svc *service.ForgotPasswordService) *ForgotPasswordHandler {
	return &ForgotPasswordHandler{svc: svc}
}

type forgotPasswordReq struct {
	Email string `json:"email"`
}

func (h *ForgotPasswordHandler) RequestReset(c *gin.Context) {
	var req forgotPasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}

	ip := c.ClientIP()
	ua := c.GetHeader("User-Agent")

	// Always respond success message even if email not found
	_ = h.svc.RequestReset(req.Email, ip, ua)

	c.JSON(http.StatusOK, gin.H{
		"message": "If that email exists, a reset link has been sent.",
	})
}

func (h *ForgotPasswordHandler) VerifyResetToken(c *gin.Context) {
	token := c.Query("token")

	ok, err := h.svc.VerifyToken(token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to verify token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"valid": ok})
}

type resetPasswordReq struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

func (h *ForgotPasswordHandler) ResetPassword(c *gin.Context) {
	var req resetPasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}

	if err := h.svc.ResetPassword(req.Token, req.NewPassword); err != nil {
		// don't over-disclose
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Password reset successful"})
}
