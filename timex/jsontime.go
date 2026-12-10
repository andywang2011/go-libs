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
	DateTimeLayout = "2006-01-02 15:04:05"
	DateLayout     = "2006-01-02"
)

func (t JSONTime) MarshalJSON() ([]byte, error) {
	stamp := fmt.Sprintf("%q", time.Time(t).UTC().Format(DateTimeLayout))
	return []byte(stamp), nil
}

func (t *JSONTime) UnmarshalJSON(data []byte) error {
	now, err := time.ParseInLocation(`"`+DateTimeLayout+`"`, string(data), time.UTC)
	*t = JSONTime(now)
	return err
}

func (t JSONTime) String() string {
	return time.Time(t).UTC().Format(DateTimeLayout)
}

func (t JSONTime) Value() (driver.Value, error) {
	return time.Time(t), nil
}

func (t *JSONTime) Scan(v interface{}) error {
	switch vt := v.(type) {
	case time.Time:
		*t = JSONTime(vt)
	default:
		return errors.New("unsupported Scan type")
	}
	return nil
}
