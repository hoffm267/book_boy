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

type ExternalAudiobookSearcher interface {
	SearchAudiobooks(ctx context.Context, query string) ([]ExternalAudiobookResult, error)
}

type AudibleSearcher struct {
	httpClient *http.Client
	baseURL    string
	cache      cache.Store
}

func NewAudibleSearcher(store cache.Store) *AudibleSearcher {
	return &AudibleSearcher{
		httpClient: &http.Client{Timeout: 6 * time.Second},
		baseURL:    "https://api.audible.com",
		cache:      store,
	}
}

type audibleCatalogResponse struct {
	Products []struct {
		ASIN             string `json:"asin"`
		Title            string `json:"title"`
		RuntimeLengthMin int    `json:"runtime_length_min"`
		Authors          []struct {
			Name string `json:"name"`
		} `json:"authors"`
		Narrators []struct {
			Name string `json:"name"`
		} `json:"narrators"`
		ProductImages map[string]string `json:"product_images"`
	} `json:"products"`
}

func (s *AudibleSearcher) SearchAudiobooks(ctx context.Context, query string) ([]ExternalAudiobookResult, error) {
	normalized := strings.ToLower(strings.TrimSpace(query))
	if normalized == "" {
		return []ExternalAudiobookResult{}, nil
	}

	cacheKey := "search:audible:" + normalized
	if s.cache != nil {
		var cached []ExternalAudiobookResult
		if err := s.cache.Get(ctx, cacheKey, &cached); err == nil {
			return cached, nil
		}
	}

	endpoint := fmt.Sprintf(
		"%s/1.0/catalog/products?keywords=%s&num_results=8&response_groups=contributors,media,product_attrs&image_sizes=500",
		s.baseURL,
		url.QueryEscape(normalized),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "BookBoy/1.0")
	req.Header.Set("Accept", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("audible catalog request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("audible catalog returned status %d", resp.StatusCode)
	}

	var payload audibleCatalogResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode audible catalog: %w", err)
	}

	results := make([]ExternalAudiobookResult, 0, len(payload.Products))
	for _, p := range payload.Products {
		if p.Title == "" || p.RuntimeLengthMin <= 0 {
			continue
		}

		authors := make([]string, 0, len(p.Authors))
		for _, a := range p.Authors {
			if name := strings.TrimSpace(a.Name); name != "" {
				authors = append(authors, name)
			}
		}

		narrators := make([]string, 0, len(p.Narrators))
		for _, n := range p.Narrators {
			if name := strings.TrimSpace(n.Name); name != "" {
				narrators = append(narrators, name)
			}
		}

		cover := p.ProductImages["500"]
		if cover == "" {
			for _, img := range p.ProductImages {
				cover = img
				break
			}
		}

		results = append(results, ExternalAudiobookResult{
			ASIN:             strings.TrimSpace(p.ASIN),
			Title:            strings.TrimSpace(p.Title),
			Author:           strings.Join(authors, ", "),
			Narrator:         strings.Join(narrators, ", "),
			TotalLength:      formatMinutesHMS(p.RuntimeLengthMin),
			RuntimeLengthMin: p.RuntimeLengthMin,
			CoverURL:         cover,
		})
	}

	if s.cache != nil {
		_ = s.cache.Set(ctx, cacheKey, results, 10*time.Minute)
	}

	return results, nil
}

func formatMinutesHMS(mins int) string {
	h := mins / 60
	m := mins % 60
	return fmt.Sprintf("%02d:%02d:00", h, m)
}
