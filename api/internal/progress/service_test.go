package progress

import (
	"errors"
	"testing"
	"time"

	"book_boy/api/internal/catalog"
	"book_boy/api/internal/platform/httpapi"
)

type fakeProgressRepo struct {
	items      map[int]*Progress
	books      map[int]*catalog.Book
	audiobooks map[int]*catalog.Audiobook
	nextID     int
}

func newFakeProgressRepo() *fakeProgressRepo {
	return &fakeProgressRepo{
		items:      make(map[int]*Progress),
		books:      make(map[int]*catalog.Book),
		audiobooks: make(map[int]*catalog.Audiobook),
		nextID:     1,
	}
}

func (r *fakeProgressRepo) enrich(p *Progress) EnrichedProgress {
	e := EnrichedProgress{
		ID:            p.ID,
		UserID:        p.UserID,
		BookID:        p.BookID,
		AudiobookID:   p.AudiobookID,
		BookPage:      p.BookPage,
		AudiobookTime: p.AudiobookTime,
	}
	var totalPages int
	if p.BookID != nil {
		if b, ok := r.books[*p.BookID]; ok {
			cp := *b
			e.Book = &cp
			totalPages = b.TotalPages
		}
	}
	var totalLen *httpapi.Duration
	if p.AudiobookID != nil {
		if a, ok := r.audiobooks[*p.AudiobookID]; ok {
			cp := *a
			e.Audiobook = &cp
			totalLen = a.TotalLength
		}
	}
	e.CompletionPercent = CalculateCompletionPercent(e.BookPage, totalPages, e.AudiobookTime, totalLen)
	return e
}

func (r *fakeProgressRepo) ListEnrichedByUser(userID int) ([]EnrichedProgress, error) {
	out := make([]EnrichedProgress, 0)
	for _, p := range r.items {
		if p.UserID == userID {
			out = append(out, r.enrich(p))
		}
	}
	return out, nil
}

func (r *fakeProgressRepo) GetEnrichedByID(id int) (*EnrichedProgress, error) {
	p, ok := r.items[id]
	if !ok {
		return nil, nil
	}
	e := r.enrich(p)
	return &e, nil
}

func (r *fakeProgressRepo) GetByID(id int) (*Progress, error) {
	p, ok := r.items[id]
	if !ok {
		return nil, nil
	}
	cp := *p
	return &cp, nil
}

func (r *fakeProgressRepo) ExistsForUserBook(userID, bookID int) (bool, error) {
	for _, p := range r.items {
		if p.UserID == userID && p.BookID != nil && *p.BookID == bookID {
			return true, nil
		}
	}
	return false, nil
}

func (r *fakeProgressRepo) ExistsForUserAudiobook(userID, audiobookID int) (bool, error) {
	for _, p := range r.items {
		if p.UserID == userID && p.AudiobookID != nil && *p.AudiobookID == audiobookID {
			return true, nil
		}
	}
	return false, nil
}

func (r *fakeProgressRepo) Create(p *Progress) (int, error) {
	id := r.nextID
	r.nextID++
	cp := *p
	cp.ID = id
	r.items[id] = &cp
	return id, nil
}

func (r *fakeProgressRepo) Update(p *Progress) error {
	cp := *p
	r.items[p.ID] = &cp
	return nil
}

func (r *fakeProgressRepo) Delete(id int) error {
	delete(r.items, id)
	return nil
}

func (r *fakeProgressRepo) CountByBookID(bookID int) (int, error) {
	count := 0
	for _, p := range r.items {
		if p.BookID != nil && *p.BookID == bookID {
			count++
		}
	}
	return count, nil
}

func (r *fakeProgressRepo) CountByAudiobookID(audiobookID int) (int, error) {
	count := 0
	for _, p := range r.items {
		if p.AudiobookID != nil && *p.AudiobookID == audiobookID {
			count++
		}
	}
	return count, nil
}

type fakeDeleter struct {
	deleted []int
}

func (d *fakeDeleter) Delete(id int) error {
	d.deleted = append(d.deleted, id)
	return nil
}

func TestProgressService_OwnershipSyncAndOrphanCleanup(t *testing.T) {
	repo := newFakeProgressRepo()
	repo.books[1] = &catalog.Book{ID: 1, Title: "Dune", TotalPages: 300}
	repo.audiobooks[2] = &catalog.Audiobook{ID: 2, Title: "Dune", TotalLength: &httpapi.Duration{Duration: 10 * time.Hour}}

	bookDel := &fakeDeleter{}
	audioDel := &fakeDeleter{}
	svc := NewService(repo, bookDel, audioDel)

	bookID := 1
	audioID := 2
	created, err := svc.Create(10, &CreateRequest{BookID: &bookID})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if created.BookPage == nil || *created.BookPage != 1 {
		t.Fatalf("expected default page 1, got %v", created.BookPage)
	}

	// Another user cannot view or update progress
	if _, err := svc.GetByID(99, created.ID); !errors.Is(err, httpapi.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for other user, got %v", err)
	}
	if _, err := svc.UpdatePage(99, created.ID, 50); !errors.Is(err, httpapi.ErrForbidden) {
		t.Fatalf("expected ErrForbidden on UpdatePage, got %v", err)
	}

	// Link audiobook and verify page 150 syncs timestamp
	linked, err := svc.LinkAudiobook(10, created.ID, audioID)
	if err != nil {
		t.Fatalf("LinkAudiobook failed: %v", err)
	}
	if linked.AudiobookID == nil || *linked.AudiobookID != audioID {
		t.Fatalf("expected linked audiobook %d", audioID)
	}

	updated, err := svc.UpdatePage(10, created.ID, 150)
	if err != nil {
		t.Fatalf("UpdatePage failed: %v", err)
	}
	if updated.AudiobookTime == nil || updated.AudiobookTime.Duration == 0 {
		t.Fatalf("expected synced audiobook time, got %v", updated.AudiobookTime)
	}
	if updated.CompletionPercent != 50 {
		t.Fatalf("expected 50%% completion, got %d", updated.CompletionPercent)
	}

	// Deleting last progress entry cleans up orphaned book & audiobook
	if err := svc.Delete(10, created.ID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if len(bookDel.deleted) != 1 || bookDel.deleted[0] != 1 {
		t.Fatalf("expected book 1 deleted, got %v", bookDel.deleted)
	}
	if len(audioDel.deleted) != 1 || audioDel.deleted[0] != 2 {
		t.Fatalf("expected audiobook 2 deleted, got %v", audioDel.deleted)
	}
}
