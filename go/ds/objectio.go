package ds

import (
	"encoding/json"
	"fmt"
	"io"
)

// SaveObject writes logical contents; LoadObject restores into an empty object.
func SaveObject(w io.Writer, values []string) error { return SaveText(w, values) }
func LoadObject(r io.Reader, insert func(string)) error {
	v, e := LoadText(r)
	if e != nil {
		return e
	}
	for _, x := range v {
		insert(x)
	}
	return nil
}
func (l *SinglyList[T]) Values() []T { var v []T; l.Each(func(x *T) { v = append(v, *x) }); return v }
func (l *DoublyList[T]) Values() []T {
	var v []T
	for n := l.head; n != nil; n = n.next {
		v = append(v, n.Value)
	}
	return v
}
func (t *OpenTable[V]) Each(f func(string, V)) {
	for _, s := range t.slots {
		if s.state == slotUsed {
			f(s.key, s.val)
		}
	}
}

type Entry[V any] struct {
	Key   string
	Value V
}

func SaveTable[V any](w io.Writer, each func(func(string, V))) error {
	entries := []Entry[V]{}
	each(func(k string, v V) { entries = append(entries, Entry[V]{k, v}) })
	return json.NewEncoder(w).Encode(entries)
}
func LoadTable[V any](r io.Reader, put func(string, V)) error {
	var entries []Entry[V]
	if e := json.NewDecoder(r).Decode(&entries); e != nil {
		return e
	}
	for _, x := range entries {
		put(x.Key, x.Value)
	}
	return nil
}

// SaveOpenText preserves table configuration as well as entries.
func SaveOpenText[V any](w io.Writer, t *OpenTable[V]) error {
	return json.NewEncoder(w).Encode(t.Snapshot())
}
func LoadOpenText[V any](r io.Reader) (*OpenTable[V], error) {
	var s OpenSnapshot[V]
	if e := json.NewDecoder(r).Decode(&s); e != nil {
		return nil, e
	}
	return restoreOpen(s)
}
func restoreOpen[V any](s OpenSnapshot[V]) (*OpenTable[V], error) {
	if s.Capacity < 8 || s.Capacity > 1<<20 || s.Capacity&(s.Capacity-1) != 0 || !(s.MaxLoad > 0 && s.MaxLoad < 1) || float64(len(s.Entries)) > float64(s.Capacity)*s.MaxLoad {
		return nil, fmt.Errorf("invalid table configuration")
	}
	t := NewOpenTable[V](s.Double, s.Capacity, s.MaxLoad)
	for _, e := range s.Entries {
		t.Put(e.Key, e.Value)
	}
	return t, nil
}
