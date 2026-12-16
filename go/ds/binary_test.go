package ds

import (
	"bytes"
	"reflect"
	"testing"
)

func TestBinaryRoundtrip(t *testing.T) {
	for _, v := range [][]string{nil, {"", "hello", "строка"}} {
		var b bytes.Buffer
		if e := SaveBinaryObject(&b, v); e != nil {
			t.Fatal(e)
		}
		var a Array[string]
		if e := LoadBinaryObject(&b, a.Push); e != nil {
			t.Fatal(e)
		}
		if len(v) > 0 && !reflect.DeepEqual(v, a.Values()) {
			t.Fatal(a.Values())
		}
	}
	if _, e := LoadBinary(bytes.NewBufferString("bad")); e == nil {
		t.Fatal("bad input")
	}
	if e := LoadBinaryObject(bytes.NewBufferString("bad"), func(string) {}); e == nil {
		t.Fatal("bad input")
	}
}
func TestConfiguredTable(t *testing.T) {
	for _, binary := range []bool{false, true} {
		a := NewOpenTable[int](true, 32, .6)
		a.Put("x", 42)
		var b bytes.Buffer
		var e error
		var c *OpenTable[int]
		if binary {
			e = SaveBinaryTable(&b, a)
			if e == nil {
				c, e = LoadBinaryTable[int](&b)
			}
		} else {
			e = SaveOpenText(&b, a)
			if e == nil {
				c, e = LoadOpenText[int](&b)
			}
		}
		if e != nil {
			t.Fatal(e)
		}
		if !reflect.DeepEqual(a.Snapshot(), c.Snapshot()) {
			t.Fatal(c.Snapshot())
		}
	}
	if _, e := LoadOpenText[int](bytes.NewBufferString(`{"Capacity":3}`)); e == nil {
		t.Fatal("bad config")
	}
	if _, e := LoadOpenText[int](bytes.NewBufferString("!")); e == nil {
		t.Fatal("bad json")
	}
	if _, e := LoadBinaryTable[int](bytes.NewBufferString("!")); e == nil {
		t.Fatal("bad gob")
	}
}
