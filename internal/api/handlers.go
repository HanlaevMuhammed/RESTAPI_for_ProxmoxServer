package api

import (
	"Service/internal/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

var workspaceService *services.WorkspaceService

func SetWorkspaceService(svc *services.WorkspaceService) {
	workspaceService = svc
}

func HandleRoot(c *gin.Context) {
	c.Redirect(http.StatusFound, "/health")
}

func HandleHome(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"service": "Proxmox REST API",
		"version": "1.0.0",
		"endpoints": gin.H{
			"health": "/health",
			"login":  "/api/auth/login",
			"root":   "/home",
		},
	})
}

func HandleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "OK",
	})
}

// POST /api/auth/login
func HandleLogin(c *gin.Context) {
	var user struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "username и password обязательные поля",
		})
		return
	}

	loginResp, err := workspaceService.Login(user.Username, user.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, loginResp)
}

// GET /api/vms
func HandleGetVMs(c *gin.Context) {
	userID := c.GetString("user_id") // из JWT middleware
	sessionID := c.GetString("session_id")

	if userID == "" || sessionID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "не авторизован"})
		return
	}

	token := c.GetHeader("Authorization")[7:] // убираем "Bearer "

	vms, err := workspaceService.GetUserVMs(token)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"vms": vms})
}

// POST /api/vms/:id/start
func HandleStartVM(c *gin.Context) {
	vmIDstr := c.Param("id")
	vmID, err := strconv.Atoi(vmIDstr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid vm id"})
		return
	}
	token := c.GetHeader("Authorization")[7:] // убираем "Bearer "

	if err := workspaceService.StartVM(token, vmID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "VM started"})
}

func HandleStopVM(c *gin.Context) {
	vmIDStr := c.Param("id")
	vmID, err := strconv.Atoi(vmIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid vm id"})
		return
	}

	token := c.GetHeader("Authorization")[7:] // убираем "Bearer "

	if err := workspaceService.StopVM(token, vmID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "VM stopped"})
}

// GET /api/quota
func HandleGetQuota(c *gin.Context) {
	token := c.GetHeader("Authorization")[7:]

	quota, err := workspaceService.GetUserQuota(token)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, quota)
}
