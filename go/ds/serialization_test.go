package ds

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestSerialization(t *testing.T) {
	v := []string{"", "hello world", "строка", "a\x00b"}
	var b bytes.Buffer
	if err := SaveText(&b, v); err != nil {
		t.Fatal(err)
	}
	got, err := LoadText(&b)
	if err != nil || !reflect.DeepEqual(got, v) {
		t.Fatal(got, err)
	}
	if _, err = LoadText(strings.NewReader("[")); err == nil {
		t.Fatal("invalid JSON")
	}
	var a, c FullBinaryTree
	for _, x := range v[:3] {
		a.Insert(x)
	}
	if err = SaveText(&b, a.Values()); err != nil {
		t.Fatal(err)
	}
	got, err = LoadText(&b)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range got {
		c.Insert(x)
	}
	if !c.IsFull() || !reflect.DeepEqual(a.Values(), c.Values()) {
		t.Fatal("tree")
	}
}
