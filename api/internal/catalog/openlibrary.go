package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"book_boy/api/internal/platform/cache"
)

type ExternalSearcher interface {
	Search(ctx context.Context, query string) ([]ExternalBookResult, error)
}

type OpenLibrarySearcher struct {
	httpClient *http.Client
	baseURL    string
	cache      cache.Store
}

func NewOpenLibrarySearcher(store cache.Store) *OpenLibrarySearcher {
	return &OpenLibrarySearcher{
		httpClient: &http.Client{Timeout: 6 * time.Second},
		baseURL:    "https://openlibrary.org",
		cache:      store,
	}
}

type olSearchResponse struct {
	Docs []struct {
		Title               string   `json:"title"`
		AuthorName          []string `json:"author_name"`
		ISBN                []string `json:"isbn"`
		NumberOfPagesMedian int      `json:"number_of_pages_median"`
		CoverI              int      `json:"cover_i"`
	} `json:"docs"`
}

func (s *OpenLibrarySearcher) Search(ctx context.Context, query string) ([]ExternalBookResult, error) {
	normalized := strings.ToLower(strings.TrimSpace(query))
	if normalized == "" {
		return []ExternalBookResult{}, nil
	}

	cacheKey := "search:ol:" + normalized
	if s.cache != nil {
		var cached []ExternalBookResult
		if err := s.cache.Get(ctx, cacheKey, &cached); err == nil {
			return cached, nil
		}
	}

	endpoint := fmt.Sprintf(
		"%s/search.json?q=%s&limit=8&fields=title,author_name,isbn,number_of_pages_median,cover_i",
		s.baseURL,
		url.QueryEscape(normalized),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "BookBoy/1.0 (https://bookboy.app)")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("openlibrary search request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("openlibrary search returned status %d", resp.StatusCode)
	}

	var payload olSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode openlibrary search: %w", err)
	}

	results := make([]ExternalBookResult, 0, len(payload.Docs))
	for _, doc := range payload.Docs {
		if doc.Title == "" {
			continue
		}
		res := ExternalBookResult{
			Title:      doc.Title,
			TotalPages: doc.NumberOfPagesMedian,
			ISBN:       pickPreferredISBN(doc.ISBN),
		}
		if len(doc.AuthorName) > 0 {
			res.Author = doc.AuthorName[0]
		}
		if doc.CoverI > 0 {
			res.CoverURL = fmt.Sprintf("https://covers.openlibrary.org/b/id/%d-M.jpg", doc.CoverI)
		} else if res.ISBN != "" {
			res.CoverURL = fmt.Sprintf("https://covers.openlibrary.org/b/isbn/%s-M.jpg", res.ISBN)
		}
		results = append(results, res)
	}

	if s.cache != nil {
		_ = s.cache.Set(ctx, cacheKey, results, 10*time.Minute)
	}

	return results, nil
}

func pickPreferredISBN(isbns []string) string {
	var fallback string
	for _, raw := range isbns {
		clean := SanitizeISBN(raw)
		if len(clean) == 13 {
			return clean
		}
		if len(clean) == 10 && fallback == "" {
			fallback = clean
		}
	}
	return fallback
}
