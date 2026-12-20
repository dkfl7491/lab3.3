//go:build testify

package ds

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTestifyArray(t *testing.T) {
	var a Array[int]
	a.Push(1)
	require.NoError(t, a.Insert(0, 2))
	require.Equal(t, []int{2, 1}, a.Values())
	require.Error(t, a.Remove(99))
}
func TestTestifyLists(t *testing.T) {
	var s SinglyList[int]
	var d DoublyList[int]
	s.PushBack(1)
	s.PushFront(2)
	d.PushBack(1)
	d.PushFront(2)
	require.Equal(t, []int{2, 1}, s.Values())
	require.Equal(t, []int{2, 1}, d.Values())
}
func TestTestifyLinear(t *testing.T) {
	var s Stack[string]
	var q QueueADT
	s.Push("a")
	s.Push("b")
	q.Push("a")
	q.Push("b")
	v, e := s.Pop()
	require.NoError(t, e)
	require.Equal(t, "b", v)
	v, e = q.Pop()
	require.NoError(t, e)
	require.Equal(t, "a", v)
}
func TestTestifyHash(t *testing.T) {
	for _, tb := range []table{NewChainTable[int](8), NewLinearTable[int](8), NewDoubleHashTable[int](8)} {
		tb.Put("a", 1)
		tb.Put("a", 2)
		v, ok := tb.Get("a")
		require.True(t, ok)
		require.Equal(t, 2, v)
		require.True(t, tb.Delete("a"))
	}
}
func TestTestifyTree(t *testing.T) {
	var tree FullBinaryTree
	tree.Insert("a")
	require.True(t, tree.IsFull())
	tree.Insert("b")
	require.False(t, tree.IsFull())
	tree.Insert("c")
	require.True(t, tree.IsFull())
	require.True(t, tree.Contains("c"))
}
func TestTestifySerialization(t *testing.T) {
	var b bytes.Buffer
	var q QueueADT
	require.NoError(t, SaveObject(&b, []string{"a", "b"}))
	require.NoError(t, LoadObject(&b, q.Push))
	require.Equal(t, []string{"a", "b"}, q.Values())
}

func TestTestifyProbingMode(t *testing.T) {
	for _, mode := range []struct {
		name   string
		double bool
	}{{"linear", false}, {"double", true}} {
		t.Run(mode.name, func(t *testing.T) {
			h := NewOpenTable[int](mode.double, 8, .7)
			h.Put("a", 1)
			h.Put("a", 2)
			v, ok := h.Get("a")
			require.True(t, ok)
			require.Equal(t, 2, v)
			require.True(t, h.Delete("a"))
			require.False(t, h.Delete("a"))
			require.Zero(t, h.Len())
		})
	}
}

func TestTestifyAllListOperations(t *testing.T) {
	run := func(t *testing.T, list listOperations, front, back func(string)) {
		t.Helper()
		exerciseList(t, list, front, back,
			func(want, got any) { require.Equal(t, want, got) },
			func(err error) { require.NoError(t, err) },
			func(err, want error) { require.ErrorIs(t, err, want) })
	}
	t.Run("singly", func(t *testing.T) {
		var l SinglyList[string]
		run(t, &l, l.PushFront, l.PushBack)
	})
	t.Run("doubly", func(t *testing.T) {
		var l DoublyList[string]
		run(t, &l, func(s string) { l.PushFront(s) }, func(s string) { l.PushBack(s) })
	})
}

func TestTestifyFileSerialization(t *testing.T) {
	exerciseFileSerialization(t,
		func(err error) { require.NoError(t, err) },
		func(want, got any) { require.Equal(t, want, got) },
		func(err error) { require.Error(t, err) })
}
