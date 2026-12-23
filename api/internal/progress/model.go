package progress

import (
	"time"

	"book_boy/api/internal/catalog"
	"book_boy/api/internal/platform/httpapi"
)

type Progress struct {
	ID            int               `json:"id"`
	UserID        int               `json:"user_id"`
	BookID        *int              `json:"book_id,omitempty"`
	AudiobookID   *int              `json:"audiobook_id,omitempty"`
	BookPage      *int              `json:"book_page,omitempty"`
	AudiobookTime *httpapi.Duration `json:"audiobook_time,omitempty"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
}

func (p *Progress) Validate() error {
	if p.BookID == nil && p.AudiobookID == nil {
		return httpapi.InvalidInput("progress must reference at least a book_id or audiobook_id")
	}
	if p.BookPage != nil && *p.BookPage <= 0 {
		return httpapi.InvalidInput("book_page must be greater than 0")
	}
	if p.AudiobookTime != nil && p.AudiobookTime.Duration < 0 {
		return httpapi.InvalidInput("audiobook_time cannot be negative")
	}
	return nil
}

type EnrichedProgress struct {
	ID                int                `json:"id"`
	UserID            int                `json:"user_id"`
	BookID            *int               `json:"book_id,omitempty"`
	AudiobookID       *int               `json:"audiobook_id,omitempty"`
	BookPage          *int               `json:"book_page,omitempty"`
	AudiobookTime     *httpapi.Duration  `json:"audiobook_time,omitempty"`
	CompletionPercent int                `json:"completion_percent"`
	CreatedAt         time.Time          `json:"created_at"`
	UpdatedAt         time.Time          `json:"updated_at"`
	Book              *catalog.Book      `json:"book,omitempty"`
	Audiobook         *catalog.Audiobook `json:"audiobook,omitempty"`
}

type CreateRequest struct {
	BookID        *int              `json:"book_id"`
	AudiobookID   *int              `json:"audiobook_id"`
	BookPage      *int              `json:"book_page"`
	AudiobookTime *httpapi.Duration `json:"audiobook_time"`
}
