package progress

import (
	"fmt"

	"book_boy/api/internal/platform/httpapi"
)

type ResourceDeleter interface {
	Delete(id int) error
}

type Service interface {
	ListByUser(userID int) ([]EnrichedProgress, error)
	GetByID(userID, id int) (*EnrichedProgress, error)
	Create(userID int, req *CreateRequest) (*EnrichedProgress, error)
	UpdatePage(userID, id, page int) (*EnrichedProgress, error)
	UpdateTime(userID, id int, audiobookTime *httpapi.Duration) (*EnrichedProgress, error)
	LinkBook(userID, id, bookID int) (*EnrichedProgress, error)
	LinkAudiobook(userID, id, audiobookID int) (*EnrichedProgress, error)
	Delete(userID, id int) error
}

type service struct {
	repo             Repository
	bookDeleter      ResourceDeleter
	audiobookDeleter ResourceDeleter
}

func NewService(repo Repository, bookDeleter, audiobookDeleter ResourceDeleter) Service {
	return &service{
		repo:             repo,
		bookDeleter:      bookDeleter,
		audiobookDeleter: audiobookDeleter,
	}
}

func (s *service) ListByUser(userID int) ([]EnrichedProgress, error) {
	return s.repo.ListEnrichedByUser(userID)
}

func (s *service) GetByID(userID, id int) (*EnrichedProgress, error) {
	item, err := s.repo.GetEnrichedByID(id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, fmt.Errorf("%w: progress not found", httpapi.ErrNotFound)
	}
	if item.UserID != userID {
		return nil, fmt.Errorf("%w: cannot access another user's progress", httpapi.ErrForbidden)
	}
	return item, nil
}

func (s *service) Create(userID int, req *CreateRequest) (*EnrichedProgress, error) {
	p := &Progress{
		UserID:        userID,
		BookID:        req.BookID,
		AudiobookID:   req.AudiobookID,
		BookPage:      req.BookPage,
		AudiobookTime: req.AudiobookTime,
	}

	if p.BookID != nil && p.BookPage == nil {
		page := 1
		p.BookPage = &page
	}
	if p.AudiobookID != nil && p.AudiobookTime == nil {
		zero := &httpapi.Duration{Duration: 0}
		p.AudiobookTime = zero
	}

	if err := p.Validate(); err != nil {
		return nil, err
	}

	if p.BookID != nil {
		exists, err := s.repo.ExistsForUserBook(userID, *p.BookID)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("%w: progress already exists for this book", httpapi.ErrConflict)
		}
	}

	if p.AudiobookID != nil {
		exists, err := s.repo.ExistsForUserAudiobook(userID, *p.AudiobookID)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("%w: progress already exists for this audiobook", httpapi.ErrConflict)
		}
	}

	id, err := s.repo.Create(p)
	if err != nil {
		return nil, err
	}

	enriched, err := s.repo.GetEnrichedByID(id)
	if err != nil {
		return nil, err
	}

	// If both formats were provided on create with an initial page or time, sync them.
	if enriched != nil && enriched.Book != nil && enriched.Audiobook != nil {
		if req.BookPage != nil && req.AudiobookTime == nil && enriched.Book.TotalPages > 0 &&
			enriched.Audiobook.TotalLength != nil && enriched.Audiobook.TotalLength.Duration > 0 {
			return s.UpdatePage(userID, id, *req.BookPage)
		}
		if req.AudiobookTime != nil && req.BookPage == nil && enriched.Book.TotalPages > 0 &&
			enriched.Audiobook.TotalLength != nil && enriched.Audiobook.TotalLength.Duration > 0 {
			return s.UpdateTime(userID, id, req.AudiobookTime)
		}
	}

	return enriched, nil
}

func (s *service) UpdatePage(userID, id, bookPage int) (*EnrichedProgress, error) {
	item, err := s.GetByID(userID, id)
	if err != nil {
		return nil, err
	}
	if item.BookID == nil || item.Book == nil {
		return nil, httpapi.InvalidInput("progress has no linked book")
	}

	totalPages := item.Book.TotalPages
	if bookPage < 1 {
		bookPage = 1
	}
	if totalPages > 0 && bookPage > totalPages {
		bookPage = totalPages
	}

	updated := &Progress{
		ID:            item.ID,
		UserID:        item.UserID,
		BookID:        item.BookID,
		AudiobookID:   item.AudiobookID,
		BookPage:      &bookPage,
		AudiobookTime: item.AudiobookTime,
	}

	if totalPages > 0 && item.Audiobook != nil && item.Audiobook.TotalLength != nil && item.Audiobook.TotalLength.Duration > 0 {
		ts, err := PageToTimestamp(totalPages, bookPage, item.Audiobook.TotalLength.Duration)
		if err == nil {
			updated.AudiobookTime = &httpapi.Duration{Duration: ts}
		}
	}

	if err := s.repo.Update(updated); err != nil {
		return nil, err
	}
	return s.repo.GetEnrichedByID(id)
}

func (s *service) UpdateTime(userID, id int, audiobookTime *httpapi.Duration) (*EnrichedProgress, error) {
	if audiobookTime == nil || audiobookTime.Duration < 0 {
		return nil, httpapi.InvalidInput("audiobook_time cannot be negative")
	}

	item, err := s.GetByID(userID, id)
	if err != nil {
		return nil, err
	}
	if item.AudiobookID == nil || item.Audiobook == nil {
		return nil, httpapi.InvalidInput("progress has no linked audiobook")
	}

	clamped := audiobookTime.Duration
	if item.Audiobook.TotalLength != nil && item.Audiobook.TotalLength.Duration > 0 && clamped > item.Audiobook.TotalLength.Duration {
		clamped = item.Audiobook.TotalLength.Duration
	}

	updated := &Progress{
		ID:            item.ID,
		UserID:        item.UserID,
		BookID:        item.BookID,
		AudiobookID:   item.AudiobookID,
		BookPage:      item.BookPage,
		AudiobookTime: &httpapi.Duration{Duration: clamped},
	}

	if item.Book != nil && item.Book.TotalPages > 0 && item.Audiobook.TotalLength != nil && item.Audiobook.TotalLength.Duration > 0 {
		page, err := TimestampToPage(item.Book.TotalPages, clamped, item.Audiobook.TotalLength.Duration)
		if err == nil {
			updated.BookPage = &page
		}
	}

	if err := s.repo.Update(updated); err != nil {
		return nil, err
	}
	return s.repo.GetEnrichedByID(id)
}

func (s *service) LinkBook(userID, id, bookID int) (*EnrichedProgress, error) {
	item, err := s.GetByID(userID, id)
	if err != nil {
		return nil, err
	}

	if item.BookID == nil || *item.BookID != bookID {
		exists, err := s.repo.ExistsForUserBook(userID, bookID)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("%w: progress already exists for this book", httpapi.ErrConflict)
		}
	}

	page := item.BookPage
	if page == nil {
		defaultPage := 1
		page = &defaultPage
	}

	if err := s.repo.Update(&Progress{
		ID:            item.ID,
		UserID:        item.UserID,
		BookID:        &bookID,
		AudiobookID:   item.AudiobookID,
		BookPage:      page,
		AudiobookTime: item.AudiobookTime,
	}); err != nil {
		return nil, err
	}

	enriched, err := s.repo.GetEnrichedByID(id)
	if err != nil {
		return nil, err
	}

	// Sync initial book page from existing audiobook timestamp if available.
	if enriched != nil && enriched.AudiobookTime != nil && enriched.Book != nil && enriched.Book.TotalPages > 0 &&
		enriched.Audiobook != nil && enriched.Audiobook.TotalLength != nil && enriched.Audiobook.TotalLength.Duration > 0 {
		return s.UpdateTime(userID, id, enriched.AudiobookTime)
	}

	return enriched, nil
}

func (s *service) LinkAudiobook(userID, id, audiobookID int) (*EnrichedProgress, error) {
	item, err := s.GetByID(userID, id)
	if err != nil {
		return nil, err
	}

	if item.AudiobookID == nil || *item.AudiobookID != audiobookID {
		exists, err := s.repo.ExistsForUserAudiobook(userID, audiobookID)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("%w: progress already exists for this audiobook", httpapi.ErrConflict)
		}
	}

	audioTime := item.AudiobookTime
	if audioTime == nil {
		audioTime = &httpapi.Duration{Duration: 0}
	}

	if err := s.repo.Update(&Progress{
		ID:            item.ID,
		UserID:        item.UserID,
		BookID:        item.BookID,
		AudiobookID:   &audiobookID,
		BookPage:      item.BookPage,
		AudiobookTime: audioTime,
	}); err != nil {
		return nil, err
	}

	enriched, err := s.repo.GetEnrichedByID(id)
	if err != nil {
		return nil, err
	}

	// Sync initial audiobook timestamp from existing book page if available.
	if enriched != nil && enriched.BookPage != nil && enriched.Book != nil && enriched.Book.TotalPages > 0 &&
		enriched.Audiobook != nil && enriched.Audiobook.TotalLength != nil && enriched.Audiobook.TotalLength.Duration > 0 {
		return s.UpdatePage(userID, id, *enriched.BookPage)
	}

	return enriched, nil
}

func (s *service) Delete(userID, id int) error {
	item, err := s.GetByID(userID, id)
	if err != nil {
		return err
	}

	if err := s.repo.Delete(id); err != nil {
		return err
	}

	// Service-level orphan cleanup (ensures Redis cache invalidation runs too).
	if item.BookID != nil && s.bookDeleter != nil {
		count, err := s.repo.CountByBookID(*item.BookID)
		if err == nil && count == 0 {
			_ = s.bookDeleter.Delete(*item.BookID)
		}
	}

	if item.AudiobookID != nil && s.audiobookDeleter != nil {
		count, err := s.repo.CountByAudiobookID(*item.AudiobookID)
		if err == nil && count == 0 {
			_ = s.audiobookDeleter.Delete(*item.AudiobookID)
		}
	}

	return nil
}
