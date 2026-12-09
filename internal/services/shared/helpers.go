package shared

import "time"

const (
	DefaultPageSize = 10
	MaxPageSize     = 100
)

func ParseDate(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}

func ParsePartialDate(s string) (time.Time, string, error) {
	switch len(s) {
	case 4:
		t, err := time.Parse("2006", s)
		return t, "year", err
	case 7:
		t, err := time.Parse("2006-01", s)
		return t, "month", err
	default:
		t, err := time.Parse("2006-01-02", s)
		return t, "day", err
	}
}

func NormalizePrecision(p string) (string, bool) {
	switch p {
	case "":
		return "day", true
	case "day", "month", "year":
		return p, true
	default:
		return "", false
	}
}

func NormalizePage(page, limit int) (int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > MaxPageSize {
		limit = DefaultPageSize
	}
	return page, limit
}
