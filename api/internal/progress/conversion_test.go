package progress

import (
	"testing"
	"time"

	"book_boy/api/internal/platform/httpapi"
)

func TestPageToTimestampSymmetry(t *testing.T) {
	totalLen := 10 * time.Hour

	tsStart, err := PageToTimestamp(300, 1, totalLen)
	if err != nil || tsStart != 0 {
		t.Fatalf("page 1 should map to 0, got %v (err=%v)", tsStart, err)
	}

	tsEnd, err := PageToTimestamp(300, 300, totalLen)
	if err != nil || tsEnd != totalLen {
		t.Fatalf("last page should map to %v, got %v (err=%v)", totalLen, tsEnd, err)
	}

	// Round-trip page 150 -> timestamp -> page 150
	tsMid, err := PageToTimestamp(300, 150, totalLen)
	if err != nil {
		t.Fatalf("PageToTimestamp mid error: %v", err)
	}
	backPage, err := TimestampToPage(300, tsMid, totalLen)
	if err != nil || backPage != 150 {
		t.Fatalf("round-trip expected page 150, got %d (err=%v)", backPage, err)
	}
}

func TestTimestampToPageBoundaries(t *testing.T) {
	totalLen := 10 * time.Hour

	pStart, err := TimestampToPage(300, 0, totalLen)
	if err != nil || pStart != 1 {
		t.Fatalf("0s should map to page 1, got %d (err=%v)", pStart, err)
	}

	pEnd, err := TimestampToPage(300, totalLen, totalLen)
	if err != nil || pEnd != 300 {
		t.Fatalf("end should map to page 300, got %d (err=%v)", pEnd, err)
	}
}

func TestCalculateCompletionPercent(t *testing.T) {
	p := 150
	dur := &httpapi.Duration{Duration: 5 * time.Hour}
	tot := &httpapi.Duration{Duration: 10 * time.Hour}

	if got := CalculateCompletionPercent(&p, 300, dur, tot); got != 50 {
		t.Fatalf("expected 50, got %d", got)
	}
	if got := CalculateCompletionPercent(&p, 300, nil, nil); got != 50 {
		t.Fatalf("book-only expected 50, got %d", got)
	}
	if got := CalculateCompletionPercent(nil, 0, dur, tot); got != 50 {
		t.Fatalf("audio-only expected 50, got %d", got)
	}
}
