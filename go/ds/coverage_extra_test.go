package ds

import (
	"fmt"
	"testing"
)

func TestArrayAccessBoundaries(t *testing.T) {
	var a Array[int]
	if a.Len() != 0 {
		t.Fatal("new array not empty")
	}
	a.Push(10)
	a.Push(20)
	if err := a.Set(1, 30); err != nil {
		t.Fatal(err)
	}
	if v, err := a.Get(1); err != nil || v != 30 {
		t.Fatal(v, err)
	}
	for _, i := range []int{-1, 2} {
		if _, err := a.Get(i); err != ErrIndex {
			t.Fatal("Get", i, err)
		}
		if err := a.Set(i, 0); err != ErrIndex {
			t.Fatal("Set", i, err)
		}
		if err := a.Remove(i); err != ErrIndex {
			t.Fatal("Remove", i, err)
		}
	}
	if err := a.Remove(0); err != nil {
		t.Fatal(err)
	}
	if a.Len() != 1 {
		t.Fatal(a.Len())
	}
}
func TestStackPeekAndLength(t *testing.T) {
	var s Stack[int]
	if _, err := s.Peek(); err != ErrEmptyStack {
		t.Fatal(err)
	}
	s.Push(1)
	s.Push(2)
	if v, err := s.Peek(); err != nil || v != 2 || s.Len() != 2 {
		t.Fatal(v, err)
	}
	for _, want := range []int{2, 1} {
		if v, err := s.Pop(); err != nil || v != want {
			t.Fatal(v, err)
		}
	}
	if !s.Empty() || s.Len() != 0 {
		t.Fatal("stack not empty")
	}
}
func TestChainStatistics(t *testing.T) {
	h := NewChainTable[int](1)
	if m, a := h.Stats(); m != 0 || a != 0 || h.LoadFactor() != 0 {
		t.Fatal(m, a)
	}
	for i := 0; i < 5; i++ {
		h.Put(fmt.Sprint(i), i)
	}
	if h.LoadFactor() != 5.0/8 {
		t.Fatal(h.LoadFactor())
	}
	if m, a := h.Stats(); m < 1 || a < 1 || a > float64(m) {
		t.Fatal(m, a)
	}
}
func TestOpenFullCapacity(t *testing.T) {
	for _, mode := range []bool{false, true} {
		t.Run(fmt.Sprint(mode), func(t *testing.T) {
			h := NewOpenTable[int](mode, 8, 1)
			for i := 0; i < 8; i++ {
				h.Put(fmt.Sprint(i), i)
			}
			if h.LoadFactor() != 1 {
				t.Fatal(h.LoadFactor())
			}
			if _, ok := h.Get("missing"); ok {
				t.Fatal("unexpected key")
			}
			if !h.Delete("0") {
				t.Fatal("delete failed")
			}
			h.Put("replacement", 42)
			h.Put("overflow", 43)
			if h.Len() != 9 || h.Resizes == 0 {
				t.Fatal(h.Len(), h.Resizes)
			}
			for k, w := range map[string]int{"replacement": 42, "overflow": 43, "1": 1} {
				if v, ok := h.Get(k); !ok || v != w {
					t.Fatal(k, v)
				}
			}
		})
	}
}
func TestEmptyListFrontAndSetLength(t *testing.T) {
	var d DoublyList[int]
	n := d.PushFront(1)
	d.MoveToBack(n)
	if d.Front() != n || d.Len() != 1 {
		t.Fatal("doubly list")
	}
	var s SinglyList[int]
	s.PushFront(1)
	if s.Len() != 1 {
		t.Fatal("singly list")
	}
	set := NewSet()
	set.Add("a")
	if set.Len() != 1 {
		t.Fatal(set.Len())
	}
}

// Each subtest exercises only one probing strategy, allowing isolated coverage.
func TestProbingMode(t *testing.T) {
	for _, mode := range []struct {
		name   string
		double bool
	}{{"linear", false}, {"double", true}} {
		t.Run(mode.name, func(t *testing.T) {
			var h *OpenTable[int]
			if mode.double {
				h = NewDoubleHashTable[int](17)
			} else {
				h = NewLinearTable[int](17)
			}
			for i := 0; i < 100; i++ {
				k := fmt.Sprint(i)
				h.Put(k, i)
				h.Put(k, i+1)
				if v, ok := h.Get(k); !ok || v != i+1 {
					t.Fatal(k, v)
				}
			}
			if h.Len() != 100 || h.LoadFactor() <= 0 {
				t.Fatal("size or load")
			}
			for i := 0; i < 100; i++ {
				k := fmt.Sprint(i)
				if !h.Delete(k) || h.Delete(k) {
					t.Fatal(k)
				}
			}
			if _, ok := h.Get("missing"); ok {
				t.Fatal("missing key")
			}
			u := NewOpenTable[int](mode.double, 8, 1)
			for i := 0; i < 8; i++ {
				u.Put(fmt.Sprint(i), i)
			}
			if _, ok := u.Get("missing"); ok {
				t.Fatal("missing key")
			}
			if !u.Delete("0") {
				t.Fatal("delete")
			}
			u.Put("replacement", 42)
			u.Put("overflow", 43)
			if u.Len() != 9 || u.Resizes == 0 {
				t.Fatal("growth")
			}
			for k, w := range map[string]int{"replacement": 42, "overflow": 43, "1": 1} {
				if v, ok := u.Get(k); !ok || v != w {
					t.Fatal(k, v)
				}
			}
			z := NewOpenTable[int](mode.double, 8, .9)
			for i := 0; i < 6; i++ {
				z.Put(fmt.Sprint(i), i)
			}
			for i := 0; i < 6; i += 2 {
				if !z.Delete(fmt.Sprint(i)) {
					t.Fatal(i)
				}
			}
			for i := 0; i < 1000; i++ {
				k := fmt.Sprint("t", i)
				z.Put(k, i)
				if !z.Delete(k) {
					t.Fatal(k)
				}
			}
			if z.Len() != 3 || len(z.slots) > 16 {
				t.Fatal("tombstone cleanup")
			}
		})
	}
}
