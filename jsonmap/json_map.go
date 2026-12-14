// Package jsonmap provides JSONMap, a map[string]any that is stored as a JSON column and (un)marshals as a JSON object.
package jsonmap

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// JSONMap is a JSON object that implements driver.Valuer and sql.Scanner.
type JSONMap map[string]interface{}

// Value implements driver.Valuer; a nil map is stored as NULL.
func (m JSONMap) Value() (driver.Value, error) {
	if m == nil {
		return nil, nil
	}
	ba, err := m.MarshalJSON()
	return string(ba), err
}

// Scan implements sql.Scanner for []byte and string column values.
func (m *JSONMap) Scan(val interface{}) error {
	var ba []byte
	switch v := val.(type) {
	case nil: // NULL column
		*m = nil
		return nil
	case []byte:
		ba = v
	case string:
		ba = []byte(v)
	default:
		return fmt.Errorf("jsonmap: cannot scan %T", val)
	}
	return m.UnmarshalJSON(ba)
}

// MarshalJSON implements json.Marshaler.
func (m JSONMap) MarshalJSON() ([]byte, error) {
	if m == nil {
		return []byte("null"), nil
	}
	t := map[string]interface{}(m)
	return json.Marshal(t)
}

// UnmarshalJSON implements json.Unmarshaler.
func (m *JSONMap) UnmarshalJSON(b []byte) error {
	var t map[string]interface{}
	if err := json.Unmarshal(b, &t); err != nil {
		return err // leave *m unchanged
	}
	*m = t // JSON null gives a nil map
	return nil
}

// GormDataType makes GORM migrations use the database's JSON column type without
// this package depending on GORM. PostgreSQL users who want jsonb set
// `gorm:"type:jsonb"` on the field.
func (m JSONMap) GormDataType() string {
	return "json"
}
