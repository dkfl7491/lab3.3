package ds

import "testing"

func TestQueueTree(t *testing.T) {
	var q QueueADT
	if _, e := q.Pop(); e == nil {
		t.Fatal("empty")
	}
	q.Push("a")
	q.Push("b")
	if len(q.Values()) != 2 {
		t.Fatal("size")
	}
	if v, _ := q.Pop(); v != "a" {
		t.Fatal(v)
	}
	if v, _ := q.Get(); v != "b" {
		t.Fatal(v)
	}
	var tr FullBinaryTree
	if !tr.IsFull() {
		t.Fatal("empty")
	}
	for _, v := range []string{"a", "b", "c", "d", "e"} {
		tr.Insert(v)
		if !tr.Contains(v) {
			t.Fatal(v)
		}
	}
	if !tr.IsFull() || tr.Contains("z") || len(tr.Values()) != 5 {
		t.Fatal("tree")
	}
	tr.Insert("f")
	if tr.IsFull() {
		t.Fatal("not full")
	}
}
func BenchmarkQueue(b *testing.B) {
	var q QueueADT
	for i := 0; i < b.N; i++ {
		q.Push("a")
		if _, err := q.Pop(); err != nil {
			b.Fatal(err)
		}
	}
}
