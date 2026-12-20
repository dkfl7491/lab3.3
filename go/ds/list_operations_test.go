package ds

import (
	"errors"
	"reflect"
	"testing"
)

type listOperations interface {
	InsertBefore(string, string) error
	InsertAfter(string, string) error
	RemoveFront() error
	RemoveBack() error
	RemoveBefore(string) error
	RemoveAfter(string) error
	RemoveValue(string) error
	Contains(string) bool
	Get(int) (string, error)
	Values() []string
	Len() int
}

// Shared semantic scenario for both list implementations, including errors.
func exerciseList(t *testing.T, l listOperations, pushFront, pushBack func(string),
	equal func(any, any), noError func(error), errorIs func(error, error)) {
	t.Helper()
	checkValues := func(want ...string) {
		t.Helper()
		equal(want, l.Values())
		equal(len(want), l.Len())
		for i, w := range want {
			v, err := l.Get(i)
			noError(err)
			equal(w, v)
		}
		if d, ok := l.(*DoublyList[string]); ok {
			n := d.tail
			for i := len(want) - 1; i >= 0; i-- {
				if n == nil {
					t.Fatal("broken reverse links")
				}
				equal(want[i], n.Value)
				n = n.prev
			}
			if n != nil {
				t.Fatal("unexpected predecessor")
			}
		}
	}
	errorIs(l.RemoveFront(), ErrListEmpty)
	errorIs(l.RemoveBack(), ErrListEmpty)
	errorIs(l.RemoveValue("x"), ErrListTarget)
	errorIs(l.RemoveBefore("x"), ErrListTarget)
	errorIs(l.RemoveAfter("x"), ErrListTarget)
	errorIs(l.InsertBefore("x", "y"), ErrListTarget)
	errorIs(l.InsertAfter("x", "y"), ErrListTarget)
	_, err := l.Get(0)
	errorIs(err, ErrListIndex)
	_, err = l.Get(-1)
	errorIs(err, ErrListIndex)

	pushBack("B")
	noError(l.InsertBefore("B", "A"))
	noError(l.InsertAfter("B", "D"))
	noError(l.InsertBefore("D", "C"))
	noError(l.InsertAfter("B", "X"))
	checkValues("A", "B", "X", "C", "D")
	equal(true, l.Contains("C"))
	equal(false, l.Contains("missing"))
	errorIs(l.RemoveBefore("A"), ErrListNeighbor)
	errorIs(l.RemoveAfter("D"), ErrListNeighbor)
	errorIs(l.InsertBefore("missing", "X"), ErrListTarget)
	errorIs(l.InsertAfter("missing", "X"), ErrListTarget)
	errorIs(l.RemoveBefore("missing"), ErrListTarget)
	errorIs(l.RemoveAfter("missing"), ErrListTarget)
	errorIs(l.RemoveValue("missing"), ErrListTarget)
	_, err = l.Get(l.Len())
	errorIs(err, ErrListIndex)
	checkValues("A", "B", "X", "C", "D")

	noError(l.RemoveBefore("C")) // removes X from the middle
	checkValues("A", "B", "C", "D")
	noError(l.RemoveBefore("B")) // removes the head
	noError(l.RemoveAfter("B"))  // removes C from the middle
	noError(l.RemoveAfter("B"))  // removes the tail
	noError(l.InsertAfter("B", "E"))
	checkValues("B", "E")
	noError(l.RemoveBack())
	noError(l.RemoveBack()) // single element
	equal(0, l.Len())
	pushFront("Y")
	pushBack("Z")
	pushBack("W")
	noError(l.RemoveBack()) // traverse to predecessor
	noError(l.RemoveValue("Y"))
	noError(l.RemoveFront())
	equal(0, len(l.Values()))

	// Duplicate targets: only first occurrence is used.
	pushFront("A")
	pushBack("A")
	pushBack("B")
	noError(l.InsertAfter("A", "Q"))
	checkValues("A", "Q", "A", "B")
	noError(l.RemoveValue("A"))
	checkValues("Q", "A", "B")
	noError(l.RemoveValue("A"))
	checkValues("Q", "B")
	noError(l.RemoveValue("B")) // tail
	noError(l.RemoveValue("Q")) // sole element
	equal(0, l.Len())
}

func TestAllListOperations(t *testing.T) {
	run := func(t *testing.T, l listOperations, front, back func(string)) {
		t.Helper()
		exerciseList(t, l, front, back,
			func(want, got any) {
				if !reflect.DeepEqual(want, got) {
					t.Fatalf("want %v, got %v", want, got)
				}
			},
			func(err error) {
				if err != nil {
					t.Fatal(err)
				}
			},
			func(err, want error) {
				if !errors.Is(err, want) {
					t.Fatalf("want %v, got %v", want, err)
				}
			})
	}
	t.Run("singly", func(t *testing.T) {
		var l SinglyList[string]
		run(t, &l, l.PushFront, l.PushBack)
		if l.head != nil || l.tail != nil {
			t.Fatal("empty list links")
		}
	})
	t.Run("doubly", func(t *testing.T) {
		var l DoublyList[string]
		run(t, &l, func(x string) { l.PushFront(x) }, func(x string) { l.PushBack(x) })
		if l.head != nil || l.tail != nil {
			t.Fatal("empty list links")
		}
	})
}
