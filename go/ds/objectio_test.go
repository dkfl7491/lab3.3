package ds

import (
	"bytes"
	"reflect"
	"testing"
)

func TestObjects(t *testing.T) {
	check := func(values []string, put func(string), get func() []string) {
		t.Helper()
		var b bytes.Buffer
		if e := SaveObject(&b, values); e != nil {
			t.Fatal(e)
		}
		if e := LoadObject(&b, put); e != nil {
			t.Fatal(e)
		}
		if !reflect.DeepEqual(values, get()) {
			t.Fatal("roundtrip")
		}
	}
	v := []string{"a", "b", "c"}
	var a Array[string]
	check(v, a.Push, a.Values)
	var s Stack[string]
	check(v, s.Push, s.Values)
	var q QueueADT
	check(v, q.Push, q.Values)
	var l SinglyList[string]
	check(v, l.PushBack, l.Values)
	var d DoublyList[string]
	check(v, func(x string) { d.PushBack(x) }, d.Values)
	var tree FullBinaryTree
	check(v, tree.Insert, tree.Values)
	set := NewSet()
	check([]string{"a"}, func(x string) { set.Add(x) }, set.Values)
	for _, mode := range []bool{false, true} {
		a := NewOpenTable[string](mode, 8, .7)
		b := NewOpenTable[string](mode, 8, .7)
		a.Put("k", "v")
		var buf bytes.Buffer
		if e := SaveTable(&buf, a.Each); e != nil {
			t.Fatal(e)
		}
		if e := LoadTable(&buf, b.Put); e != nil {
			t.Fatal(e)
		}
		if x, ok := b.Get("k"); !ok || x != "v" {
			t.Fatal("table")
		}
	}
	a1 := NewChainTable[string](8)
	b1 := NewChainTable[string](8)
	a1.Put("k", "v")
	var buf bytes.Buffer
	if e := SaveTable(&buf, a1.Each); e != nil {
		t.Fatal(e)
	}
	if e := LoadTable(&buf, b1.Put); e != nil {
		t.Fatal(e)
	}
	if x, ok := b1.Get("k"); !ok || x != "v" {
		t.Fatal("chain")
	}
	if LoadObject(bytes.NewBufferString("!"), a.Push) == nil {
		t.Fatal("invalid")
	}
	if LoadTable(bytes.NewBufferString("!"), b1.Put) == nil {
		t.Fatal("invalid")
	}
}

func TestEmptyObjects(t *testing.T) {
	var a Array[string]
	var b bytes.Buffer
	if err := SaveObject(&b, a.Values()); err != nil {
		t.Fatal(err)
	}
	if err := LoadObject(&b, a.Push); err != nil {
		t.Fatal(err)
	}
	if len(a.Values()) != 0 {
		t.Fatal("not empty")
	}
	var tree FullBinaryTree
	for i := 0; i < 31; i++ {
		tree.Insert("x")
		if tree.IsFull() != (i%2 == 0) {
			t.Fatal(i)
		}
	}
}
