package catalog

import (
	"net/http"
	"strconv"
	"strings"

	"book_boy/api/internal/platform/httpapi"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	books      BookService
	audiobooks AudiobookService
}

func NewHandler(books BookService, audiobooks AudiobookService) *Handler {
	return &Handler{
		books:      books,
		audiobooks: audiobooks,
	}
}

func (h *Handler) RegisterRoutes(r gin.IRouter) {
	books := r.Group("/books")
	{
		books.GET("", h.GetAllBooks)
		books.GET("/search", h.SearchBooks)
		books.GET("/search/external", h.SearchExternalBooks)
		books.GET("/:id", h.GetBookByID)
		books.POST("", h.CreateBook)
		books.PUT("/:id", h.UpdateBook)
		books.DELETE("/:id", h.DeleteBook)
	}

	audiobooks := r.Group("/audiobooks")
	{
		audiobooks.GET("", h.GetAllAudiobooks)
		audiobooks.GET("/search", h.SearchAudiobooks)
		audiobooks.GET("/search/external", h.SearchExternalAudiobooks)
		audiobooks.GET("/:id", h.GetAudiobookByID)
		audiobooks.POST("", h.CreateAudiobook)
		audiobooks.PUT("/:id", h.UpdateAudiobook)
		audiobooks.DELETE("/:id", h.DeleteAudiobook)
	}
}

func (h *Handler) GetAllBooks(c *gin.Context) {
	books, err := h.books.GetAll()
	if err != nil {
		httpapi.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, books)
}

func (h *Handler) GetBookByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid book ID"})
		return
	}
	book, err := h.books.GetByID(id)
	if err != nil {
		httpapi.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, book)
}

func (h *Handler) CreateBook(c *gin.Context) {
	var book Book
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	saved, err := h.books.CreateOrFind(&book)
	if err != nil {
		httpapi.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, saved)
}

func (h *Handler) UpdateBook(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid book ID"})
		return
	}
	var book Book
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	book.ID = id

	updated, err := h.books.Update(&book)
	if err != nil {
		httpapi.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, updated)
}

func (h *Handler) DeleteBook(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid book ID"})
		return
	}
	if err := h.books.Delete(id); err != nil {
		httpapi.RespondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) SearchBooks(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		q = strings.TrimSpace(c.Query("title"))
	}
	if q == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing q query parameter"})
		return
	}
	books, err := h.books.SearchLocal(q)
	if err != nil {
		httpapi.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, books)
}

func (h *Handler) SearchExternalBooks(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing q query parameter"})
		return
	}
	results, err := h.books.SearchExternal(c.Request.Context(), q)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "external book search unavailable"})
		return
	}
	c.JSON(http.StatusOK, results)
}

func (h *Handler) GetAllAudiobooks(c *gin.Context) {
	audiobooks, err := h.audiobooks.GetAll()
	if err != nil {
		httpapi.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, audiobooks)
}

func (h *Handler) GetAudiobookByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid audiobook ID"})
		return
	}
	audiobook, err := h.audiobooks.GetByID(id)
	if err != nil {
		httpapi.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, audiobook)
}

func (h *Handler) CreateAudiobook(c *gin.Context) {
	var audiobook Audiobook
	if err := c.ShouldBindJSON(&audiobook); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	saved, err := h.audiobooks.Create(&audiobook)
	if err != nil {
		httpapi.RespondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, saved)
}

func (h *Handler) UpdateAudiobook(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid audiobook ID"})
		return
	}
	var audiobook Audiobook
	if err := c.ShouldBindJSON(&audiobook); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	audiobook.ID = id

	updated, err := h.audiobooks.Update(&audiobook)
	if err != nil {
		httpapi.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, updated)
}

func (h *Handler) DeleteAudiobook(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid audiobook ID"})
		return
	}
	if err := h.audiobooks.Delete(id); err != nil {
		httpapi.RespondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) SearchAudiobooks(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		q = strings.TrimSpace(c.Query("title"))
	}
	if q == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing q query parameter"})
		return
	}
	audiobooks, err := h.audiobooks.SearchLocal(q)
	if err != nil {
		httpapi.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, audiobooks)
}

func (h *Handler) SearchExternalAudiobooks(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing q query parameter"})
		return
	}
	results, err := h.audiobooks.SearchExternal(c.Request.Context(), q)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "external audiobook search unavailable"})
		return
	}
	c.JSON(http.StatusOK, results)
}
