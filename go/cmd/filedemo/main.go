package main

import (
	"fmt"
	"log"
	"reflect"

	"lab3/ds"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	var singly ds.SinglyList[string]
	var doubly ds.DoublyList[string]

	singly.PushBack("B")
	singly.PushFront("A")
	check(singly.InsertAfter("B", "D"))
	check(singly.InsertBefore("D", "C"))
	check(singly.RemoveAfter("C"))
	check(singly.RemoveBefore("C"))
	fmt.Println("Singly:", singly.Values())
	check(singly.RemoveFront())
	check(singly.RemoveBack())
	fmt.Println("Singly empty:", singly.Len() == 0)

	doubly.PushBack("B")
	doubly.PushFront("A")
	check(doubly.InsertAfter("B", "D"))
	check(doubly.InsertBefore("D", "C"))
	check(doubly.RemoveAfter("C"))
	check(doubly.RemoveBefore("C"))
	fmt.Println("Doubly:", doubly.Values())
	check(doubly.RemoveValue("A"))
	v, err := doubly.Get(0)
	check(err)
	fmt.Println("Doubly Get(0):", v, "Contains(C):", doubly.Contains("C"))

	var a, binary, text ds.Array[string]
	for _, value := range []string{"A", "B", "C"} {
		a.Push(value)
	}
	check(ds.SaveBinaryFile("demo-go.bin", a.Values()))
	check(ds.LoadBinaryFile("demo-go.bin", binary.Push))
	check(ds.SaveTextFile("demo-go.json", a.Values()))
	check(ds.LoadTextFile("demo-go.json", text.Push))
	binaryOK := reflect.DeepEqual(a.Values(), binary.Values())
	textOK := reflect.DeepEqual(a.Values(), text.Values())
	fmt.Println("Gob file: demo-go.bin", binary.Values(), "round-trip:", binaryOK)
	fmt.Println("JSON file: demo-go.json", text.Values(), "round-trip:", textOK)
	if !binaryOK || !textOK {
		log.Fatal("round-trip failed")
	}
}
