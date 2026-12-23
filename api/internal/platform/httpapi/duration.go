package httpapi

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Duration marshals between HH:MM:SS (or HH:MM) JSON strings and PostgreSQL INTERVAL values.
type Duration struct {
	time.Duration
}

func (d *Duration) MarshalJSON() ([]byte, error) {
	if d == nil {
		return []byte("null"), nil
	}
	return []byte(fmt.Sprintf("%q", formatHMS(d.Duration))), nil
}

func (d *Duration) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	var str string
	if err := json.Unmarshal(b, &str); err != nil {
		return fmt.Errorf("duration must be a string (HH:MM:SS): %w", err)
	}
	parsed, err := ParseHMS(str)
	if err != nil {
		return err
	}
	d.Duration = parsed
	return nil
}

func (d *Duration) Scan(value any) error {
	if value == nil {
		d.Duration = 0
		return nil
	}
	var raw string
	switch v := value.(type) {
	case []byte:
		raw = string(v)
	case string:
		raw = v
	default:
		return fmt.Errorf("cannot scan %T into Duration", value)
	}

	parsed, err := ParseHMS(raw)
	if err != nil {
		return err
	}
	d.Duration = parsed
	return nil
}

func (d Duration) Value() (driver.Value, error) {
	return formatHMS(d.Duration), nil
}

func formatHMS(dur time.Duration) string {
	totalSeconds := int(dur.Seconds())
	if totalSeconds < 0 {
		totalSeconds = 0
	}
	h := totalSeconds / 3600
	m := (totalSeconds % 3600) / 60
	s := totalSeconds % 60
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}

// ParseHMS parses "H:MM" or "H:MM:SS" (with optional fractional seconds from Postgres INTERVAL).
func ParseHMS(raw string) (time.Duration, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, InvalidInput("duration cannot be empty")
	}

	parts := strings.Split(s, ":")
	if len(parts) != 2 && len(parts) != 3 {
		return 0, InvalidInput("duration must use HH:MM or HH:MM:SS format")
	}

	hours, err := strconv.Atoi(parts[0])
	if err != nil || hours < 0 {
		return 0, InvalidInput("invalid hours in duration")
	}

	minutes, err := strconv.Atoi(parts[1])
	if err != nil || minutes < 0 || minutes >= 60 {
		return 0, InvalidInput("invalid minutes in duration")
	}

	seconds := 0
	if len(parts) == 3 {
		secPart := strings.SplitN(parts[2], ".", 2)[0]
		seconds, err = strconv.Atoi(secPart)
		if err != nil || seconds < 0 || seconds >= 60 {
			return 0, InvalidInput("invalid seconds in duration")
		}
	}

	return time.Duration(hours)*time.Hour +
		time.Duration(minutes)*time.Minute +
		time.Duration(seconds)*time.Second, nil
}
