package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	shutdownToken string
	trigger       func()
}

func NewAdminHandler(shutdownToken string, trigger func()) *AdminHandler {
	return &AdminHandler{shutdownToken: shutdownToken, trigger: trigger}
}

func (h *AdminHandler) Shutdown(c *gin.Context) {
	if h.shutdownToken == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "not enabled"})
		return
	}

	got := c.GetHeader("X-Shutdown-Token")
	if got == "" || got != h.shutdownToken {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// Respond first; shutdown is triggered asynchronously.
	c.JSON(http.StatusAccepted, gin.H{"status": "shutting down"})

	if h.trigger != nil {
		h.trigger()
	}
}
