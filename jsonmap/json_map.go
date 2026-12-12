// Package jsonmap provides JSONMap, a map[string]any that is stored as a JSON column and (un)marshals as a JSON object.
package jsonmap

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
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
	case []byte:
		ba = v
	case string:
		ba = []byte(v)
	default:
		return errors.New(fmt.Sprint("Failed to unmarshal JSONB value:", val))
	}
	t := map[string]interface{}{}
	err := json.Unmarshal(ba, &t)
	*m = t
	return err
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
	t := map[string]interface{}{}
	err := json.Unmarshal(b, &t)
	*m = t
	return err
}

// GormDataType makes GORM migrations use the database's JSON column type without
// this package depending on GORM. PostgreSQL users who want jsonb set
// `gorm:"type:jsonb"` on the field.
func (m JSONMap) GormDataType() string {
	return "json"
}
