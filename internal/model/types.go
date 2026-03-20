package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

// JSON is a custom type for JSONB columns.
type JSON map[string]interface{}

func (j JSON) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

func (j *JSON) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to scan JSON: expected []byte, got %T", value)
	}
	return json.Unmarshal(bytes, j)
}

// Float64Array is a custom type for float8[] columns.
type Float64Array []float64

func (a Float64Array) Value() (driver.Value, error) {
	if a == nil {
		return nil, nil
	}
	strs := make([]string, len(a))
	for i, v := range a {
		strs[i] = fmt.Sprintf("%f", v)
	}
	return "{" + strings.Join(strs, ",") + "}", nil
}

func (a *Float64Array) Scan(value interface{}) error {
	if value == nil {
		*a = nil
		return nil
	}
	str, ok := value.(string)
	if !ok {
		bytes, ok2 := value.([]byte)
		if !ok2 {
			return fmt.Errorf("failed to scan Float64Array: expected string or []byte, got %T", value)
		}
		str = string(bytes)
	}
	str = strings.Trim(str, "{}")
	if str == "" {
		*a = Float64Array{}
		return nil
	}
	parts := strings.Split(str, ",")
	result := make(Float64Array, len(parts))
	for i, p := range parts {
		var v float64
		_, err := fmt.Sscanf(strings.TrimSpace(p), "%f", &v)
		if err != nil {
			return fmt.Errorf("failed to parse float at index %d: %w", i, err)
		}
		result[i] = v
	}
	*a = result
	return nil
}
