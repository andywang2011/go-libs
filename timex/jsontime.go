// Package timex provides JSONTime, a UTC timestamp with a fixed "2006-01-02 15:04:05" JSON and SQL representation.
package timex

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"time"
)

// JSONTime is a "2006-01-02 15:04:05" JSON timestamp. The wire format carries no
// zone, so it is always UTC.
type JSONTime time.Time

const (
	// DateTimeLayout is the JSON layout of JSONTime.
	DateTimeLayout = "2006-01-02 15:04:05"
	// DateLayout is a date-only layout.
	DateLayout = "2006-01-02"
)

// MarshalJSON implements json.Marshaler using DateTimeLayout in UTC.
func (t JSONTime) MarshalJSON() ([]byte, error) {
	stamp := fmt.Sprintf("%q", time.Time(t).UTC().Format(DateTimeLayout))
	return []byte(stamp), nil
}

// UnmarshalJSON implements json.Unmarshaler; the value is parsed as UTC.
func (t *JSONTime) UnmarshalJSON(data []byte) error {
	if string(data) == "null" { // encoding/json convention: null is a no-op
		return nil
	}
	now, err := time.ParseInLocation(`"`+DateTimeLayout+`"`, string(data), time.UTC)
	if err != nil {
		return err // leave *t unchanged
	}
	*t = JSONTime(now)
	return nil
}

// String formats the time with DateTimeLayout in UTC.
func (t JSONTime) String() string {
	return time.Time(t).UTC().Format(DateTimeLayout)
}

// Value implements driver.Valuer.
func (t JSONTime) Value() (driver.Value, error) {
	return time.Time(t), nil
}

// Scan implements sql.Scanner for time.Time column values. A NULL column
// yields the zero time instead of an error.
func (t *JSONTime) Scan(v interface{}) error {
	switch vt := v.(type) {
	case nil:
		*t = JSONTime{}
	case time.Time:
		*t = JSONTime(vt)
	case []byte: // MySQL without parseTime=true
		return t.scanText(string(vt))
	case string:
		return t.scanText(vt)
	default:
		return errors.New("unsupported Scan type")
	}
	return nil
}

// scanText parses a "2006-01-02 15:04:05" column value as UTC.
func (t *JSONTime) scanText(s string) error {
	parsed, err := time.ParseInLocation(DateTimeLayout, s, time.UTC)
	if err != nil {
		return fmt.Errorf("timex: cannot scan %q: %w", s, err)
	}
	*t = JSONTime(parsed)
	return nil
}
