package ds

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func exerciseFileSerialization(t *testing.T, noError func(error), equal func(any, any), isError func(error)) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "object.bin")
	textPath := filepath.Join(dir, "object.json")
	values := []string{"", "hello world", "строка", "a\x00b"}

	// Each source object is saved and restored from a real file into a fresh object.
	check := func(name string, source []string, newObject func() (func(string), func() []string)) {
		t.Helper()
		t.Log(name)
		put, get := newObject()
		if err := SaveBinaryFile(path, source); err != nil {
			t.Fatal(err)
		}
		noError(LoadBinaryFile(path, put))
		equal(source, get())
		put, get = newObject()
		noError(SaveTextFile(textPath, source))
		noError(LoadTextFile(textPath, put))
		equal(source, get())
	}
	var a Array[string]
	var s SinglyList[string]
	var d DoublyList[string]
	var q QueueADT
	var st Stack[string]
	var tree FullBinaryTree
	set := NewSet()
	for _, v := range values {
		a.Push(v)
		s.PushBack(v)
		d.PushBack(v)
		q.Push(v)
		st.Push(v)
		tree.Insert(v)
		set.Add(v)
	}
	check("array", a.Values(), func() (func(string), func() []string) {
		var x Array[string]
		return x.Push, x.Values
	})
	check("singly", s.Values(), func() (func(string), func() []string) {
		var x SinglyList[string]
		return x.PushBack, x.Values
	})
	check("doubly", d.Values(), func() (func(string), func() []string) {
		var x DoublyList[string]
		return func(v string) { x.PushBack(v) }, x.Values
	})
	check("queue", q.Values(), func() (func(string), func() []string) {
		var x QueueADT
		return x.Push, x.Values
	})
	check("stack", st.Values(), func() (func(string), func() []string) {
		var x Stack[string]
		return x.Push, x.Values
	})
	check("tree", tree.Values(), func() (func(string), func() []string) {
		var x FullBinaryTree
		return x.Insert, x.Values
	})
	check("set", set.Values(), func() (func(string), func() []string) {
		x := NewSet()
		return func(v string) { x.Add(v) }, x.Values
	})

	// Generic sequences also support non-string element types.
	var numbers Array[int]
	numbers.Push(7)
	numbers.Push(9)
	var restored Array[int]
	noError(SaveBinaryFile(path, numbers.Values()))
	noError(LoadBinaryFile(path, restored.Push))
	equal(numbers.Values(), restored.Values())

	chain := NewChainTable[int](8)
	chain.Put("a", 10)
	chain.Put("b", 20)
	for _, binary := range []bool{false, true} {
		c := NewChainTable[int](8)
		if binary {
			noError(SaveBinaryEntriesFile(path, chain.Each))
			noError(LoadBinaryEntriesFile(path, c.Put))
		} else {
			noError(SaveTextEntriesFile(textPath, chain.Each))
			noError(LoadTextEntriesFile(textPath, c.Put))
		}
		equal(chain.Len(), c.Len())
		chain.Each(func(k string, want int) {
			got, ok := c.Get(k)
			equal(true, ok)
			equal(want, got)
		})
	}

	for _, mode := range []bool{false, true} {
		o := NewOpenTable[int](mode, 32, .6)
		o.Put("a", 10)
		o.Put("b", 20)
		for _, binary := range []bool{false, true} {
			var c *OpenTable[int]
			var err error
			if binary {
				noError(SaveOpenBinaryFile(path, o))
				c, err = LoadOpenBinaryFile[int](path)
			} else {
				noError(SaveOpenTextFile(textPath, o))
				c, err = LoadOpenTextFile[int](textPath)
			}
			noError(err)
			equal(o.Snapshot().Capacity, c.Snapshot().Capacity)
			equal(o.Snapshot().Double, c.Snapshot().Double)
			equal(o.Snapshot().MaxLoad, c.Snapshot().MaxLoad)
			equal(o.Len(), c.Len())
			o.Each(func(k string, want int) {
				got, ok := c.Get(k)
				equal(true, ok)
				equal(want, got)
			})
		}
	}

	var empty Array[string]
	noError(SaveBinaryFile(path, []string(nil)))
	noError(LoadBinaryFile(path, empty.Push))
	equal(0, empty.Len())
	noError(SaveTextFile(textPath, []string(nil)))
	noError(LoadTextFile(textPath, empty.Push))
	equal(0, empty.Len())

	// Missing file, invalid destination and malformed payload.
	missing := filepath.Join(dir, "missing", "state.bin")
	isError(SaveBinaryFile(missing, values))
	isError(SaveTextFile(missing, values))
	isError(LoadBinaryFile(missing, empty.Push))
	isError(LoadTextFile(missing, empty.Push))
	noError(os.WriteFile(path, []byte{0xff}, 0600))
	noError(os.WriteFile(textPath, []byte("!"), 0600))
	isError(LoadBinaryFile(path, empty.Push))
	isError(LoadTextFile(textPath, empty.Push))
	_, e := LoadOpenBinaryFile[int](path)
	isError(e)
	_, e = LoadOpenTextFile[int](textPath)
	isError(e)
	equal(0, empty.Len())
	isError(writeFile(path, func(io.Writer) error { return fmt.Errorf("encoder failed") }))
}

func TestFileSerialization(t *testing.T) {
	exerciseFileSerialization(t,
		func(err error) {
			if err != nil {
				t.Fatal(err)
			}
		},
		func(want, got any) {
			if !reflect.DeepEqual(want, got) {
				t.Fatalf("want %v, got %v", want, got)
			}
		},
		func(err error) {
			if err == nil {
				t.Fatal("expected an error")
			}
		})
}
