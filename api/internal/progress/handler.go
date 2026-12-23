package progress

import (
	"net/http"
	"strconv"

	"book_boy/api/internal/platform/httpapi"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{service: svc}
}

func (h *Handler) RegisterRoutes(r gin.IRouter) {
	group := r.Group("/progress")
	group.GET("", h.List)
	group.GET("/enriched", h.List)
	group.GET("/:id", h.GetByID)
	group.POST("", h.Create)
	group.PATCH("/:id/page", h.UpdatePage)
	group.PATCH("/:id/time", h.UpdateTime)
	group.PATCH("/:id/book", h.LinkBook)
	group.PATCH("/:id/audiobook", h.LinkAudiobook)
	group.DELETE("/:id", h.Delete)
}

func (h *Handler) List(c *gin.Context) {
	userID, ok := httpapi.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	items, err := h.service.ListByUser(userID)
	if err != nil {
		httpapi.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) GetByID(c *gin.Context) {
	userID, ok := httpapi.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid progress ID"})
		return
	}

	item, err := h.service.GetByID(userID, id)
	if err != nil {
		httpapi.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handler) Create(c *gin.Context) {
	userID, ok := httpapi.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	created, err := h.service.Create(userID, &req)
	if err != nil {
		httpapi.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, created)
}

type updatePageRequest struct {
	Page int `json:"page" binding:"required,min=1"`
}

func (h *Handler) UpdatePage(c *gin.Context) {
	userID, ok := httpapi.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid progress ID"})
		return
	}

	var req updatePageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.service.UpdatePage(userID, id, req.Page)
	if err != nil {
		httpapi.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, updated)
}

type updateTimeRequest struct {
	AudiobookTime *httpapi.Duration `json:"audiobook_time" binding:"required"`
}

func (h *Handler) UpdateTime(c *gin.Context) {
	userID, ok := httpapi.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid progress ID"})
		return
	}

	var req updateTimeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.service.UpdateTime(userID, id, req.AudiobookTime)
	if err != nil {
		httpapi.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, updated)
}

type linkBookRequest struct {
	BookID int `json:"book_id" binding:"required,min=1"`
}

func (h *Handler) LinkBook(c *gin.Context) {
	userID, ok := httpapi.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid progress ID"})
		return
	}

	var req linkBookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.service.LinkBook(userID, id, req.BookID)
	if err != nil {
		httpapi.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, updated)
}

type linkAudiobookRequest struct {
	AudiobookID int `json:"audiobook_id" binding:"required,min=1"`
}

func (h *Handler) LinkAudiobook(c *gin.Context) {
	userID, ok := httpapi.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid progress ID"})
		return
	}

	var req linkAudiobookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.service.LinkAudiobook(userID, id, req.AudiobookID)
	if err != nil {
		httpapi.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, updated)
}

func (h *Handler) Delete(c *gin.Context) {
	userID, ok := httpapi.UserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid progress ID"})
		return
	}

	if err := h.service.Delete(userID, id); err != nil {
		httpapi.RespondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
