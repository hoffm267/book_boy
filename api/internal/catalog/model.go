package catalog

import (
	"strings"
	"unicode"

	"book_boy/api/internal/platform/httpapi"
)

type MetadataStatus string

const (
	MetadataStatusPending MetadataStatus = "pending"
	MetadataStatusReady   MetadataStatus = "ready"
	MetadataStatusFailed  MetadataStatus = "failed"
)

type Book struct {
	ID             int            `json:"id"`
	ISBN           string         `json:"isbn,omitempty"`
	Title          string         `json:"title"`
	Author         string         `json:"author,omitempty"`
	TotalPages     int            `json:"total_pages"`
	CoverURL       string         `json:"cover_url,omitempty"`
	MetadataStatus MetadataStatus `json:"metadata_status"`
}

func (b *Book) Validate() error {
	b.ISBN = SanitizeISBN(b.ISBN)
	b.Title = strings.TrimSpace(b.Title)
	b.Author = strings.TrimSpace(b.Author)
	b.CoverURL = strings.TrimSpace(b.CoverURL)

	if b.ISBN == "" && b.Title == "" {
		return httpapi.InvalidInput("either isbn or title is required")
	}
	if len(b.Title) > 500 {
		return httpapi.InvalidInput("title cannot exceed 500 characters")
	}
	if len(b.Author) > 300 {
		return httpapi.InvalidInput("author cannot exceed 300 characters")
	}
	if b.TotalPages < 0 {
		return httpapi.InvalidInput("total_pages cannot be negative")
	}
	if b.ISBN == "" && b.TotalPages <= 0 {
		return httpapi.InvalidInput("total_pages must be greater than 0 when adding a book manually")
	}
	return nil
}

// SanitizeISBN strips non-ISBN characters while preserving digits and trailing 'X' for ISBN-10.
func SanitizeISBN(raw string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(raw) {
		switch {
		case unicode.IsDigit(r):
			b.WriteRune(r)
		case r == 'x' || r == 'X':
			b.WriteRune('X')
		}
	}
	return b.String()
}

type AudiobookChapter struct {
	Title     string `json:"title"`
	StartSec  int    `json:"start_sec"`
	LengthSec int    `json:"length_sec"`
}

type Audiobook struct {
	ID             int                `json:"id"`
	ASIN           string             `json:"asin,omitempty"`
	Title          string             `json:"title" binding:"required,min=1,max=500"`
	Author         string             `json:"author,omitempty"`
	Narrator       string             `json:"narrator,omitempty"`
	TotalLength    *httpapi.Duration  `json:"total_length" binding:"required"`
	CoverURL       string             `json:"cover_url,omitempty"`
	Chapters       []AudiobookChapter `json:"chapters,omitempty"`
	MetadataStatus MetadataStatus     `json:"metadata_status"`
}

func (a *Audiobook) Validate() error {
	a.ASIN = strings.ToUpper(strings.TrimSpace(a.ASIN))
	a.Title = strings.TrimSpace(a.Title)
	a.Author = strings.TrimSpace(a.Author)
	a.Narrator = strings.TrimSpace(a.Narrator)
	a.CoverURL = strings.TrimSpace(a.CoverURL)
	if a.Title == "" {
		return httpapi.InvalidInput("title cannot be empty")
	}
	if len(a.Title) > 500 {
		return httpapi.InvalidInput("title cannot exceed 500 characters")
	}
	if a.TotalLength == nil || a.TotalLength.Duration <= 0 {
		return httpapi.InvalidInput("total_length must be greater than 0")
	}
	return nil
}

type ExternalBookResult struct {
	Title      string `json:"title"`
	Author     string `json:"author,omitempty"`
	ISBN       string `json:"isbn,omitempty"`
	TotalPages int    `json:"total_pages"`
	CoverURL   string `json:"cover_url,omitempty"`
}

type ExternalAudiobookResult struct {
	ASIN             string `json:"asin,omitempty"`
	Title            string `json:"title"`
	Author           string `json:"author,omitempty"`
	Narrator         string `json:"narrator,omitempty"`
	TotalLength      string `json:"total_length"`
	RuntimeLengthMin int    `json:"runtime_length_min"`
	CoverURL         string `json:"cover_url,omitempty"`
}

type BookCreatedEvent struct {
	BookID    int    `json:"book_id"`
	ISBN      string `json:"isbn"`
	CreatedAt string `json:"created_at"`
}

type BookMetadataFetchedEvent struct {
	BookID     int    `json:"book_id"`
	ISBN       string `json:"isbn"`
	Title      string `json:"title"`
	TotalPages int    `json:"total_pages"`
	Author     string `json:"author,omitempty"`
	Publisher  string `json:"publisher,omitempty"`
	CoverURL   string `json:"cover_url,omitempty"`
	Success    bool   `json:"success"`
	Error      string `json:"error,omitempty"`
}

type AudiobookCreatedEvent struct {
	AudiobookID int    `json:"audiobook_id"`
	ASIN        string `json:"asin"`
	CreatedAt   string `json:"created_at"`
}

type AudiobookMetadataFetchedEvent struct {
	AudiobookID      int                `json:"audiobook_id"`
	ASIN             string             `json:"asin"`
	Title            string             `json:"title,omitempty"`
	Author           string             `json:"author,omitempty"`
	Narrator         string             `json:"narrator,omitempty"`
	CoverURL         string             `json:"cover_url,omitempty"`
	RuntimeLengthSec int                `json:"runtime_length_sec,omitempty"`
	Chapters         []AudiobookChapter `json:"chapters,omitempty"`
	Success          bool               `json:"success"`
	Error            string             `json:"error,omitempty"`
}
