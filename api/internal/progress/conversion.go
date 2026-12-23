package progress

import (
	"fmt"
	"math"
	"time"

	"book_boy/api/internal/platform/httpapi"
)

// PageToTimestamp converts a 1-based book page to a timestamp inside the audiobook.
// Page 1 maps to 00:00:00 and the last page maps to totalLength using (totalPages - 1).
func PageToTimestamp(totalPages int, bookPage int, totalLength time.Duration) (time.Duration, error) {
	if totalPages <= 0 {
		return 0, fmt.Errorf("totalPages must be > 0")
	}
	if totalLength <= 0 {
		return 0, fmt.Errorf("totalLength must be > 0")
	}
	if bookPage < 1 {
		bookPage = 1
	}
	if bookPage > totalPages {
		bookPage = totalPages
	}
	if totalPages == 1 {
		return totalLength, nil
	}
	prop := float64(bookPage-1) / float64(totalPages-1)
	secs := prop * totalLength.Seconds()
	return time.Duration(math.Round(secs)) * time.Second, nil
}

// TimestampToPage converts an audiobook timestamp to a 1-based book page.
// 00:00:00 maps to Page 1 and totalLength maps to totalPages using (totalPages - 1).
func TimestampToPage(totalPages int, audiobookTime, totalLength time.Duration) (int, error) {
	if totalPages <= 0 {
		return 0, fmt.Errorf("totalPages must be > 0")
	}
	if totalLength <= 0 {
		return 0, fmt.Errorf("totalLength must be > 0")
	}
	if audiobookTime < 0 {
		audiobookTime = 0
	}
	if audiobookTime > totalLength {
		audiobookTime = totalLength
	}
	if totalPages == 1 {
		return 1, nil
	}
	pageF := audiobookTime.Seconds()/totalLength.Seconds()*float64(totalPages-1) + 1
	page := int(math.Round(pageF))
	if page < 1 {
		return 1, nil
	}
	if page > totalPages {
		return totalPages, nil
	}
	return page, nil
}

// CalculateCompletionPercent is the single source of truth for progress percentage across the app.
func CalculateCompletionPercent(bookPage *int, totalPages int, audiobookTime, totalLength *httpapi.Duration) int {
	hasBook := bookPage != nil && totalPages > 0
	hasAudio := audiobookTime != nil && totalLength != nil && totalLength.Duration > 0

	var bookPct, audioPct float64
	if hasBook {
		bookPct = math.Min(float64(*bookPage)/float64(totalPages)*100, 100)
	}
	if hasAudio {
		audioPct = math.Min(audiobookTime.Duration.Seconds()/totalLength.Duration.Seconds()*100, 100)
	}

	switch {
	case hasBook && hasAudio:
		return int(math.Round((bookPct + audioPct) / 2))
	case hasBook:
		return int(math.Round(bookPct))
	case hasAudio:
		return int(math.Round(audioPct))
	default:
		return 0
	}
}
