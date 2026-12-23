package catalog

import (
	"context"
	"fmt"
	"log"
	"time"

	"book_boy/api/internal/platform/cache"
	"book_boy/api/internal/platform/events"
	"book_boy/api/internal/platform/httpapi"
)

type BookService interface {
	GetAll() ([]Book, error)
	GetByID(id int) (*Book, error)
	CreateOrFind(book *Book) (*Book, error)
	Update(book *Book) (*Book, error)
	Delete(id int) error
	SearchLocal(query string) ([]Book, error)
	SearchExternal(ctx context.Context, query string) ([]ExternalBookResult, error)
	ApplyMetadata(event BookMetadataFetchedEvent) (*Book, error)
}

type bookService struct {
	repo      BookRepository
	cache     cache.Store
	publisher events.Publisher
	searcher  ExternalSearcher
}

func NewBookService(repo BookRepository, store cache.Store, publisher events.Publisher, searcher ExternalSearcher) BookService {
	return &bookService{
		repo:      repo,
		cache:     store,
		publisher: publisher,
		searcher:  searcher,
	}
}

func bookCacheKey(id int) string {
	return fmt.Sprintf("book:%d", id)
}

func (s *bookService) GetAll() ([]Book, error) {
	return s.repo.GetAll()
}

func (s *bookService) GetByID(id int) (*Book, error) {
	if s.cache != nil {
		var cached Book
		if err := s.cache.Get(context.Background(), bookCacheKey(id), &cached); err == nil {
			return &cached, nil
		}
	}

	book, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if book == nil {
		return nil, fmt.Errorf("%w: book not found", httpapi.ErrNotFound)
	}

	if s.cache != nil {
		_ = s.cache.Set(context.Background(), bookCacheKey(id), book, 10*time.Minute)
	}
	return book, nil
}

func (s *bookService) CreateOrFind(book *Book) (*Book, error) {
	if err := book.Validate(); err != nil {
		return nil, err
	}

	if book.ISBN != "" {
		existing, err := s.repo.GetByISBN(book.ISBN)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			return existing, nil
		}
	}

	needsFetch := book.ISBN != "" && (book.Title == "" || book.TotalPages == 0)
	if needsFetch {
		book.MetadataStatus = MetadataStatusPending
	} else {
		book.MetadataStatus = MetadataStatusReady
	}

	id, err := s.repo.Create(book)
	if err != nil {
		return nil, err
	}
	book.ID = id

	shouldEnrich := book.ISBN != "" && (needsFetch || book.Author == "" || book.CoverURL == "")
	if shouldEnrich && s.publisher != nil {
		event := BookCreatedEvent{
			BookID:    id,
			ISBN:      book.ISBN,
			CreatedAt: time.Now().UTC().Format(time.RFC3339),
		}
		if err := s.publisher.Publish("book.created", event); err != nil {
			log.Printf("Warning: failed to publish book.created for book %d: %v", id, err)
		}
	}

	return book, nil
}

func (s *bookService) Update(book *Book) (*Book, error) {
	if err := book.Validate(); err != nil {
		return nil, err
	}

	existing, err := s.repo.GetByID(book.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, fmt.Errorf("%w: book not found", httpapi.ErrNotFound)
	}

	if book.MetadataStatus == "" {
		book.MetadataStatus = MetadataStatusReady
	}

	if err := s.repo.Update(book); err != nil {
		return nil, err
	}

	if s.cache != nil {
		_ = s.cache.Delete(context.Background(), bookCacheKey(book.ID))
	}
	return book, nil
}

func (s *bookService) Delete(id int) error {
	if err := s.repo.Delete(id); err != nil {
		return err
	}
	if s.cache != nil {
		_ = s.cache.Delete(context.Background(), bookCacheKey(id))
	}
	return nil
}

func (s *bookService) SearchLocal(query string) ([]Book, error) {
	return s.repo.SearchByTitle(query)
}

func (s *bookService) SearchExternal(ctx context.Context, query string) ([]ExternalBookResult, error) {
	if s.searcher == nil {
		return []ExternalBookResult{}, nil
	}
	return s.searcher.Search(ctx, query)
}

func (s *bookService) ApplyMetadata(event BookMetadataFetchedEvent) (*Book, error) {
	book, err := s.repo.GetByID(event.BookID)
	if err != nil {
		return nil, err
	}
	if book == nil {
		return nil, fmt.Errorf("%w: book %d not found", httpapi.ErrNotFound, event.BookID)
	}

	if !event.Success {
		if book.MetadataStatus == MetadataStatusPending {
			book.MetadataStatus = MetadataStatusFailed
			if err := s.repo.Update(book); err != nil {
				return nil, err
			}
			if s.cache != nil {
				_ = s.cache.Delete(context.Background(), bookCacheKey(book.ID))
			}
		}
		return book, nil
	}

	if book.Title == "" || book.MetadataStatus == MetadataStatusPending {
		if event.Title != "" {
			book.Title = event.Title
		}
	}
	if book.TotalPages == 0 || book.MetadataStatus == MetadataStatusPending {
		if event.TotalPages > 0 {
			book.TotalPages = event.TotalPages
		}
	}
	if book.Author == "" && event.Author != "" {
		book.Author = event.Author
	}
	if book.CoverURL == "" && event.CoverURL != "" {
		book.CoverURL = event.CoverURL
	}
	book.MetadataStatus = MetadataStatusReady

	if err := s.repo.Update(book); err != nil {
		return nil, err
	}
	if s.cache != nil {
		_ = s.cache.Delete(context.Background(), bookCacheKey(book.ID))
	}
	return book, nil
}
