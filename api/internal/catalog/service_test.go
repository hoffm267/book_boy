package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"book_boy/api/internal/platform/httpapi"
)

type fakeBookRepo struct {
	books  map[int]*Book
	nextID int
}

func newFakeBookRepo() *fakeBookRepo {
	return &fakeBookRepo{books: make(map[int]*Book), nextID: 1}
}

func (r *fakeBookRepo) GetAll() ([]Book, error) {
	out := make([]Book, 0, len(r.books))
	for _, b := range r.books {
		out = append(out, *b)
	}
	return out, nil
}

func (r *fakeBookRepo) GetByID(id int) (*Book, error) {
	b, ok := r.books[id]
	if !ok {
		return nil, nil
	}
	cp := *b
	return &cp, nil
}

func (r *fakeBookRepo) GetByISBN(isbn string) (*Book, error) {
	for _, b := range r.books {
		if b.ISBN == isbn && isbn != "" {
			cp := *b
			return &cp, nil
		}
	}
	return nil, nil
}

func (r *fakeBookRepo) Create(book *Book) (int, error) {
	id := r.nextID
	r.nextID++
	cp := *book
	cp.ID = id
	r.books[id] = &cp
	return id, nil
}

func (r *fakeBookRepo) Update(book *Book) error {
	cp := *book
	r.books[book.ID] = &cp
	return nil
}

func (r *fakeBookRepo) Delete(id int) error {
	delete(r.books, id)
	return nil
}

func (r *fakeBookRepo) SearchByTitle(query string) ([]Book, error) {
	return r.GetAll()
}

type fakeAudiobookRepo struct {
	items  map[int]*Audiobook
	nextID int
}

func newFakeAudiobookRepo() *fakeAudiobookRepo {
	return &fakeAudiobookRepo{items: make(map[int]*Audiobook), nextID: 1}
}

func (r *fakeAudiobookRepo) GetAll() ([]Audiobook, error) {
	out := make([]Audiobook, 0, len(r.items))
	for _, a := range r.items {
		out = append(out, *a)
	}
	return out, nil
}

func (r *fakeAudiobookRepo) GetByID(id int) (*Audiobook, error) {
	a, ok := r.items[id]
	if !ok {
		return nil, nil
	}
	cp := *a
	return &cp, nil
}

func (r *fakeAudiobookRepo) GetByASIN(asin string) (*Audiobook, error) {
	for _, a := range r.items {
		if a.ASIN == asin && asin != "" {
			cp := *a
			return &cp, nil
		}
	}
	return nil, nil
}

func (r *fakeAudiobookRepo) Create(a *Audiobook) (int, error) {
	id := r.nextID
	r.nextID++
	cp := *a
	cp.ID = id
	r.items[id] = &cp
	return id, nil
}

func (r *fakeAudiobookRepo) Update(a *Audiobook) error {
	cp := *a
	r.items[a.ID] = &cp
	return nil
}

func (r *fakeAudiobookRepo) Delete(id int) error {
	delete(r.items, id)
	return nil
}

func (r *fakeAudiobookRepo) SearchByTitle(query string) ([]Audiobook, error) {
	return r.GetAll()
}

type fakePublisher struct {
	keys   []string
	events []any
}

func (p *fakePublisher) Publish(routingKey string, event any) error {
	p.keys = append(p.keys, routingKey)
	p.events = append(p.events, event)
	return nil
}

type fakeBroadcaster struct {
	eventTypes []string
	payloads   []any
}

func (b *fakeBroadcaster) Broadcast(eventType string, data any) {
	b.eventTypes = append(b.eventTypes, eventType)
	b.payloads = append(b.payloads, data)
}

func TestSanitizeISBN(t *testing.T) {
	if got := SanitizeISBN("978-0-14-312755-0"); got != "9780143127550" {
		t.Fatalf("got %q", got)
	}
	if got := SanitizeISBN("0-8044-2957-x"); got != "080442957X" {
		t.Fatalf("expected ISBN-10 X preserved, got %q", got)
	}
}

func TestBookService_CreateOrFind_AndApplyMetadata(t *testing.T) {
	repo := newFakeBookRepo()
	pub := &fakePublisher{}
	svc := NewBookService(repo, nil, pub, nil)

	created, err := svc.CreateOrFind(&Book{ISBN: "978-0-14-312755-0"})
	if err != nil {
		t.Fatalf("CreateOrFind failed: %v", err)
	}
	if created.MetadataStatus != MetadataStatusPending {
		t.Fatalf("expected pending status, got %s", created.MetadataStatus)
	}
	if len(pub.keys) != 1 || pub.keys[0] != "book.created" {
		t.Fatalf("expected book.created published, got %v", pub.keys)
	}

	again, err := svc.CreateOrFind(&Book{ISBN: "9780143127550"})
	if err != nil {
		t.Fatalf("second CreateOrFind failed: %v", err)
	}
	if again.ID != created.ID || len(pub.keys) != 1 {
		t.Fatalf("expected shared book without duplicate publish")
	}

	updated, err := svc.ApplyMetadata(BookMetadataFetchedEvent{
		BookID:     created.ID,
		ISBN:       "9780143127550",
		Title:      "Dune",
		Author:     "Frank Herbert",
		TotalPages: 688,
		CoverURL:   "https://covers.openlibrary.org/b/isbn/9780143127550-M.jpg",
		Success:    true,
	})
	if err != nil {
		t.Fatalf("ApplyMetadata failed: %v", err)
	}
	if updated.MetadataStatus != MetadataStatusReady || updated.Title != "Dune" || updated.Author != "Frank Herbert" {
		t.Fatalf("unexpected updated book: %+v", updated)
	}

	manual, err := svc.CreateOrFind(&Book{Title: "My Local Book", TotalPages: 250})
	if err != nil {
		t.Fatalf("manual CreateOrFind failed: %v", err)
	}
	if manual.MetadataStatus != MetadataStatusReady || manual.ISBN != "" {
		t.Fatalf("unexpected manual book: %+v", manual)
	}
}

func TestAudiobookService_ASINAndChapters(t *testing.T) {
	repo := newFakeAudiobookRepo()
	pub := &fakePublisher{}
	svc := NewAudiobookService(repo, nil, pub, nil)

	created, err := svc.Create(&Audiobook{
		ASIN:        "b002v1of70",
		Title:       "Dune",
		Author:      "Frank Herbert",
		Narrator:    "Scott Brick",
		TotalLength: &httpapi.Duration{Duration: 21*time.Hour + 2*time.Minute},
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if created.ASIN != "B002V1OF70" {
		t.Fatalf("expected uppercase ASIN, got %q", created.ASIN)
	}
	if len(pub.keys) != 1 || pub.keys[0] != "audiobook.created" {
		t.Fatalf("expected audiobook.created published, got %v", pub.keys)
	}

	// Same ASIN returns shared audiobook without duplicate event
	again, err := svc.Create(&Audiobook{
		ASIN:        "B002V1OF70",
		Title:       "Dune",
		TotalLength: &httpapi.Duration{Duration: 21 * time.Hour},
	})
	if err != nil || again.ID != created.ID || len(pub.keys) != 1 {
		t.Fatalf("expected ASIN deduplication")
	}

	// ApplyMetadata attaches chapters and refines duration
	updated, err := svc.ApplyMetadata(AudiobookMetadataFetchedEvent{
		AudiobookID:      created.ID,
		ASIN:             "B002V1OF70",
		RuntimeLengthSec: 75735,
		Chapters: []AudiobookChapter{
			{Title: "Book One: Dune", StartSec: 0, LengthSec: 3600},
			{Title: "Chapter 2", StartSec: 3600, LengthSec: 2400},
		},
		Success: true,
	})
	if err != nil {
		t.Fatalf("ApplyMetadata failed: %v", err)
	}
	if len(updated.Chapters) != 2 || updated.TotalLength.Duration != 75735*time.Second {
		t.Fatalf("unexpected updated audiobook: %+v", updated)
	}
}

func TestAudibleSearcher_ParsesCatalogResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"products": [
				{
					"asin": "B0092FI0ZB",
					"title": "The Fellowship of the Ring",
					"runtime_length_min": 1107,
					"authors": [{"name": "J.R.R. Tolkien"}],
					"narrators": [{"name": "Rob Inglis"}],
					"product_images": {"500": "https://m.media-amazon.com/images/I/lotr.jpg"}
				}
			]
		}`))
	}))
	defer srv.Close()

	searcher := &AudibleSearcher{
		httpClient: srv.Client(),
		baseURL:    srv.URL,
	}

	results, err := searcher.SearchAudiobooks(context.Background(), "fellowship")
	if err != nil {
		t.Fatalf("SearchAudiobooks failed: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	got := results[0]
	if got.ASIN != "B0092FI0ZB" || got.TotalLength != "18:27:00" || got.Narrator != "Rob Inglis" {
		t.Fatalf("unexpected Audible result: %+v", got)
	}
}

func TestMetadataConsumer_RoutesBookAndAudiobookEvents(t *testing.T) {
	bookRepo := newFakeBookRepo()
	bookSvc := NewBookService(bookRepo, nil, nil, nil)
	audioRepo := newFakeAudiobookRepo()
	audioSvc := NewAudiobookService(audioRepo, nil, nil, nil)
	broadcaster := &fakeBroadcaster{}
	consumer := NewMetadataConsumer(nil, bookSvc, audioSvc, broadcaster)

	// Malformed JSON -> dead-letter (requeue=false)
	requeue, err := consumer.handleMessage("book.metadata_fetched", []byte("{bad json"))
	if err == nil || requeue {
		t.Fatalf("expected non-requeueable error on bad json")
	}

	// Missing book -> dead-letter
	payload, _ := json.Marshal(BookMetadataFetchedEvent{BookID: 999, Success: true})
	requeue, err = consumer.handleMessage("book.metadata_fetched", payload)
	if !errors.Is(err, httpapi.ErrNotFound) || requeue {
		t.Fatalf("expected ErrNotFound with requeue=false")
	}

	// Book failure -> failed status + SSE broadcast
	b, _ := bookSvc.CreateOrFind(&Book{ISBN: "0000000000"})
	failPayload, _ := json.Marshal(BookMetadataFetchedEvent{BookID: b.ID, Success: false, Error: "not found"})
	if requeue, err = consumer.handleMessage("book.metadata_fetched", failPayload); err != nil || requeue {
		t.Fatalf("unexpected error on failure event: %v", err)
	}
	after, _ := bookSvc.GetByID(b.ID)
	if after.MetadataStatus != MetadataStatusFailed {
		t.Fatalf("expected failed status, got %s", after.MetadataStatus)
	}

	// Audiobook chapters fetched -> updates chapters + broadcasts SSE audiobook.metadata_fetched
	a, _ := audioSvc.Create(&Audiobook{
		ASIN:        "B002V1OF70",
		Title:       "Dune",
		TotalLength: &httpapi.Duration{Duration: 21 * time.Hour},
	})
	audioPayload, _ := json.Marshal(AudiobookMetadataFetchedEvent{
		AudiobookID: a.ID,
		ASIN:        "B002V1OF70",
		Chapters:    []AudiobookChapter{{Title: "Chapter 1", StartSec: 0, LengthSec: 1200}},
		Success:     true,
	})
	if requeue, err = consumer.handleMessage("audiobook.metadata_fetched", audioPayload); err != nil || requeue {
		t.Fatalf("unexpected error on audiobook event: %v", err)
	}
	if len(broadcaster.eventTypes) != 2 || broadcaster.eventTypes[1] != "audiobook.metadata_fetched" {
		t.Fatalf("expected audiobook.metadata_fetched broadcast, got %v", broadcaster.eventTypes)
	}
}
