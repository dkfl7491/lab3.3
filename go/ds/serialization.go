package ds

import (
	"encoding/json"
	"io"
)

// SaveText записывает последовательность элементов в JSON.
func SaveText(w io.Writer, values []string) error { return json.NewEncoder(w).Encode(values) }

// LoadText читает последовательность элементов из JSON.
func LoadText(r io.Reader) ([]string, error) {
	var values []string
	err := json.NewDecoder(r).Decode(&values)
	return values, err
}
