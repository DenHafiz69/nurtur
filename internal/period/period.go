// Package period models menstrual period start and stop dates.
// Dates are stored as local calendar strings (YYYY-MM-DD) so they never shift
// across timezones or DST boundaries.
package period

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MaxNotes        = 500
	MaxDurationDays = 60
	DateLayout      = "2006-01-02"
)

var (
	ErrNotFound       = errors.New("period: not found")
	ErrAlreadyDeleted = errors.New("period: already deleted")
	ErrAlreadyActive  = errors.New("period: another period is already active")
	ErrOverlap        = errors.New("period: overlaps another logged period")
)

// ValidationError is a user-facing field failure.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

// Period is one logged menstrual period. EndDate is empty while ongoing.
type Period struct {
	ID        int64
	AccountID int64
	StartDate string
	EndDate   string
	Notes     string
	CreatedAt time.Time
	DeletedAt *time.Time
}

// Active reports whether the period has not been ended yet.
func (p Period) Active() bool { return p.EndDate == "" && p.DeletedAt == nil }

// ParseDate parses a YYYY-MM-DD calendar date.
func ParseDate(raw string) (time.Time, error) {
	return time.Parse(DateLayout, strings.TrimSpace(raw))
}

// Validate checks date formatting, ordering, future bounds, and notes length.
// today must be formatted as YYYY-MM-DD in the server's local timezone.
func (p Period) Validate(today string) error {
	start, err := ParseDate(p.StartDate)
	if err != nil {
		return &ValidationError{Field: "start_date", Message: "Choose a valid start date."}
	}
	todayDate, todayErr := ParseDate(today)
	if todayErr == nil && start.After(todayDate) {
		return &ValidationError{Field: "start_date", Message: "Start date can't be in the future."}
	}
	if strings.TrimSpace(p.EndDate) != "" {
		end, err := ParseDate(p.EndDate)
		if err != nil {
			return &ValidationError{Field: "end_date", Message: "Choose a valid end date."}
		}
		if end.Before(start) {
			return &ValidationError{Field: "end_date", Message: "End date can't be before the start date."}
		}
		if todayErr == nil && end.After(todayDate) {
			return &ValidationError{Field: "end_date", Message: "End date can't be in the future."}
		}
		if int(end.Sub(start).Hours()/24)+1 > MaxDurationDays {
			return &ValidationError{Field: "end_date", Message: fmt.Sprintf("Keep a single period within %d days.", MaxDurationDays)}
		}
	}
	if utf8.RuneCountInString(strings.TrimSpace(p.Notes)) > MaxNotes {
		return &ValidationError{Field: "notes", Message: fmt.Sprintf("Keep notes under %d characters.", MaxNotes)}
	}
	return nil
}

// DurationDays returns the inclusive length in days. For an active period it
// counts through today (minimum 1).
func (p Period) DurationDays(today string) int {
	start, err := ParseDate(p.StartDate)
	if err != nil {
		return 0
	}
	endRaw := p.EndDate
	if endRaw == "" {
		endRaw = today
	}
	end, err := ParseDate(endRaw)
	if err != nil || end.Before(start) {
		return 1
	}
	return int(end.Sub(start).Hours()/24) + 1
}

// ContainsDate reports whether dateKey (YYYY-MM-DD) falls within this period.
func (p Period) ContainsDate(dateKey, today string) bool {
	if p.DeletedAt != nil || dateKey == "" || p.StartDate == "" {
		return false
	}
	end := p.EndDate
	if end == "" {
		end = today
	}
	return dateKey >= p.StartDate && dateKey <= end
}

// Overlaps reports whether two live periods share any calendar day.
func Overlaps(a, b Period, today string) bool {
	aEnd := a.EndDate
	if aEnd == "" {
		aEnd = today
		if aEnd < a.StartDate {
			aEnd = a.StartDate
		}
	}
	bEnd := b.EndDate
	if bEnd == "" {
		bEnd = today
		if bEnd < b.StartDate {
			bEnd = b.StartDate
		}
	}
	return a.StartDate <= bEnd && b.StartDate <= aEnd
}
