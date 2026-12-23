package auth

import (
	"net/http"

	"book_boy/api/internal/platform/httpapi"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service      Service
	demoEmail    string
	demoPassword string
}

func NewHandler(svc Service, demoEmail, demoPassword string) *Handler {
	return &Handler{
		service:      svc,
		demoEmail:    demoEmail,
		demoPassword: demoPassword,
	}
}

func (h *Handler) RegisterPublicRoutes(r gin.IRouter) {
	group := r.Group("/auth")
	group.POST("/register", h.Register)
	group.POST("/login", h.Login)
	group.POST("/demo", h.DemoLogin)
}

func (h *Handler) RegisterProtectedRoutes(r gin.IRouter) {
	r.GET("/auth/me", h.Me)
}

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.Register(&req)
	if err != nil {
		httpapi.RespondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.service.Login(&req)
	if err != nil {
		httpapi.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) DemoLogin(c *gin.Context) {
	if h.demoEmail == "" || h.demoPassword == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "demo account not available"})
		return
	}

	resp, err := h.service.Login(&LoginRequest{
		Email:    h.demoEmail,
		Password: h.demoPassword,
	})
	if err != nil {
		httpapi.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) Me(c *gin.Context) {
	userID, ok := httpapi.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	user, err := h.service.GetUserByID(userID)
	if err != nil {
		httpapi.RespondError(c, err)
		return
	}

	c.JSON(http.StatusOK, user)
}
