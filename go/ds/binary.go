package ds

import (
	"encoding/gob"
	"io"
)

// SaveBinary and LoadBinary preserve the logical sequence in Go's binary gob format.
func SaveBinary(w io.Writer, values []string) error { return gob.NewEncoder(w).Encode(values) }
func LoadBinary(r io.Reader) ([]string, error) {
	var v []string
	err := gob.NewDecoder(r).Decode(&v)
	return v, err
}
func SaveBinaryObject(w io.Writer, values []string) error { return SaveBinary(w, values) }
func LoadBinaryObject(r io.Reader, insert func(string)) error {
	v, e := LoadBinary(r)
	if e != nil {
		return e
	}
	for _, x := range v {
		insert(x)
	}
	return nil
}

type OpenSnapshot[V any] struct {
	Capacity int
	Double   bool
	MaxLoad  float64
	Entries  []Entry[V]
}

func (t *OpenTable[V]) Snapshot() OpenSnapshot[V] {
	s := OpenSnapshot[V]{Capacity: len(t.slots), Double: t.double, MaxLoad: t.maxLoad}
	t.Each(func(k string, v V) { s.Entries = append(s.Entries, Entry[V]{k, v}) })
	return s
}
func SaveBinaryTable[V any](w io.Writer, t *OpenTable[V]) error {
	return gob.NewEncoder(w).Encode(t.Snapshot())
}
func LoadBinaryTable[V any](r io.Reader) (*OpenTable[V], error) {
	var s OpenSnapshot[V]
	if e := gob.NewDecoder(r).Decode(&s); e != nil {
		return nil, e
	}
	return restoreOpen(s)
}
