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

type AudiobookService interface {
	GetAll() ([]Audiobook, error)
	GetByID(id int) (*Audiobook, error)
	Create(audiobook *Audiobook) (*Audiobook, error)
	Update(audiobook *Audiobook) (*Audiobook, error)
	Delete(id int) error
	SearchLocal(query string) ([]Audiobook, error)
	SearchExternal(ctx context.Context, query string) ([]ExternalAudiobookResult, error)
	ApplyMetadata(event AudiobookMetadataFetchedEvent) (*Audiobook, error)
}

type audiobookService struct {
	repo      AudiobookRepository
	cache     cache.Store
	publisher events.Publisher
	searcher  ExternalAudiobookSearcher
}

func NewAudiobookService(
	repo AudiobookRepository,
	store cache.Store,
	publisher events.Publisher,
	searcher ExternalAudiobookSearcher,
) AudiobookService {
	return &audiobookService{
		repo:      repo,
		cache:     store,
		publisher: publisher,
		searcher:  searcher,
	}
}

func audiobookCacheKey(id int) string {
	return fmt.Sprintf("audiobook:%d", id)
}

func (s *audiobookService) GetAll() ([]Audiobook, error) {
	return s.repo.GetAll()
}

func (s *audiobookService) GetByID(id int) (*Audiobook, error) {
	if s.cache != nil {
		var cached Audiobook
		if err := s.cache.Get(context.Background(), audiobookCacheKey(id), &cached); err == nil {
			return &cached, nil
		}
	}

	audiobook, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if audiobook == nil {
		return nil, fmt.Errorf("%w: audiobook not found", httpapi.ErrNotFound)
	}

	if s.cache != nil {
		_ = s.cache.Set(context.Background(), audiobookCacheKey(id), audiobook, 10*time.Minute)
	}
	return audiobook, nil
}

func (s *audiobookService) Create(audiobook *Audiobook) (*Audiobook, error) {
	if err := audiobook.Validate(); err != nil {
		return nil, err
	}

	if audiobook.ASIN != "" {
		existing, err := s.repo.GetByASIN(audiobook.ASIN)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			return existing, nil
		}
	}

	if audiobook.MetadataStatus == "" {
		audiobook.MetadataStatus = MetadataStatusReady
	}

	id, err := s.repo.Create(audiobook)
	if err != nil {
		return nil, err
	}
	audiobook.ID = id

	// Enrich chapters & exact second-level duration asynchronously when an ASIN is provided.
	if audiobook.ASIN != "" && len(audiobook.Chapters) == 0 && s.publisher != nil {
		event := AudiobookCreatedEvent{
			AudiobookID: id,
			ASIN:        audiobook.ASIN,
			CreatedAt:   time.Now().UTC().Format(time.RFC3339),
		}
		if err := s.publisher.Publish("audiobook.created", event); err != nil {
			log.Printf("Warning: failed to publish audiobook.created for audiobook %d: %v", id, err)
		}
	}

	return audiobook, nil
}

func (s *audiobookService) Update(audiobook *Audiobook) (*Audiobook, error) {
	if err := audiobook.Validate(); err != nil {
		return nil, err
	}
	existing, err := s.repo.GetByID(audiobook.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, fmt.Errorf("%w: audiobook not found", httpapi.ErrNotFound)
	}
	if err := s.repo.Update(audiobook); err != nil {
		return nil, err
	}
	if s.cache != nil {
		_ = s.cache.Delete(context.Background(), audiobookCacheKey(audiobook.ID))
	}
	return audiobook, nil
}

func (s *audiobookService) Delete(id int) error {
	if err := s.repo.Delete(id); err != nil {
		return err
	}
	if s.cache != nil {
		_ = s.cache.Delete(context.Background(), audiobookCacheKey(id))
	}
	return nil
}

func (s *audiobookService) SearchLocal(query string) ([]Audiobook, error) {
	return s.repo.SearchByTitle(query)
}

func (s *audiobookService) SearchExternal(ctx context.Context, query string) ([]ExternalAudiobookResult, error) {
	if s.searcher == nil {
		return []ExternalAudiobookResult{}, nil
	}
	return s.searcher.SearchAudiobooks(ctx, query)
}

func (s *audiobookService) ApplyMetadata(event AudiobookMetadataFetchedEvent) (*Audiobook, error) {
	audiobook, err := s.repo.GetByID(event.AudiobookID)
	if err != nil {
		return nil, err
	}
	if audiobook == nil {
		return nil, fmt.Errorf("%w: audiobook %d not found", httpapi.ErrNotFound, event.AudiobookID)
	}

	if !event.Success {
		return audiobook, nil
	}

	if audiobook.Author == "" && event.Author != "" {
		audiobook.Author = event.Author
	}
	if audiobook.Narrator == "" && event.Narrator != "" {
		audiobook.Narrator = event.Narrator
	}
	if audiobook.CoverURL == "" && event.CoverURL != "" {
		audiobook.CoverURL = event.CoverURL
	}
	if event.RuntimeLengthSec > 0 {
		audiobook.TotalLength = &httpapi.Duration{
			Duration: time.Duration(event.RuntimeLengthSec) * time.Second,
		}
	}
	if len(event.Chapters) > 0 {
		audiobook.Chapters = event.Chapters
	}
	audiobook.MetadataStatus = MetadataStatusReady

	if err := s.repo.Update(audiobook); err != nil {
		return nil, err
	}
	if s.cache != nil {
		_ = s.cache.Delete(context.Background(), audiobookCacheKey(audiobook.ID))
	}
	return audiobook, nil
}
