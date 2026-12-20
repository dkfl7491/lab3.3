package main

import (
	"fmt"
	"os"
	"reflect"

	"lab3/ds"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	fmt.Println("=== GO CONTROL EXAMPLE ===")

	fmt.Println("\n1. ARRAY")
	var a ds.Array[string]
	a.Push("A")
	a.Push("C")
	must(a.Insert(1, "B"))

	fmt.Println("After insertion:", a.Values())
	value, err := a.Get(1)
	must(err)
	fmt.Println("Get(1):", value)

	must(a.Remove(1))
	fmt.Println("After removal:", a.Values())

	fmt.Println("\n2. SINGLY LINKED LIST")
	var sl ds.SinglyList[string]
	sl.PushBack("B")
	sl.PushFront("A")
	sl.PushBack("C")

	fmt.Println("Initial list:", sl.Values())
	sl.RemoveFirst(func(v *string) bool {
		return *v == "B"
	})
	fmt.Println("After removing B:", sl.Values())

	fmt.Println("\n3. DOUBLY LINKED LIST")
	var dl ds.DoublyList[string]
	dl.PushBack("A")
	node := dl.PushBack("B")
	dl.PushBack("C")

	fmt.Println("Initial list:", dl.Values())
	dl.Remove(node)
	fmt.Println("After removing B:", dl.Values())

	fmt.Println("\n4. QUEUE (FIFO)")
	var q ds.QueueADT
	q.Push("A")
	q.Push("B")
	q.Push("C")

	fmt.Println("Initial queue:", q.Values())
	value, err = q.Pop()
	must(err)
	fmt.Println("Pop:", value)
	value, err = q.Get()
	must(err)
	fmt.Println("Front:", value)

	fmt.Println("\n5. STACK (LIFO)")
	var s ds.Stack[string]
	s.Push("A")
	s.Push("B")
	s.Push("C")

	fmt.Println("Pushed: A B C")
	value, err = s.Pop()
	must(err)
	fmt.Println("Pop:", value)
	value, err = s.Peek()
	must(err)
	fmt.Println("Top:", value)

	fmt.Println("\n6. HASH SET")
	set := ds.NewSet()
	set.Add("A")
	set.Add("B")

	fmt.Println("Duplicate A added:", set.Add("A"))
	fmt.Println("Contains B:", set.Has("B"))
	set.Delete("B")
	fmt.Println("After removing B:", set.Values())

	fmt.Println("\n7. HASH TABLE (CHAINING)")
	chain := ds.NewChainTable[int](16)
	chain.Put("Alice", 10)
	chain.Put("Bob", 20)
	chain.Put("Alice", 30)

	number, found := chain.Get("Alice")
	fmt.Println("Alice:", number, "Found:", found)
	chain.Delete("Bob")
	_, found = chain.Get("Bob")
	fmt.Println("Contains Bob:", found)

	fmt.Println("\n8. OPEN ADDRESSING")
	for _, mode := range []bool{false, true} {
		table := ds.NewOpenTable[int](mode, 16, 0.7)

		if mode {
			fmt.Println("Double hashing")
		} else {
			fmt.Println("Linear probing")
		}

		table.Put("Alice", 10)
		table.Put("Bob", 20)
		table.Put("Alice", 30)

		number, found := table.Get("Alice")
		fmt.Println("Alice:", number, "Found:", found)

		table.Delete("Bob")
		_, found = table.Get("Bob")
		fmt.Println("Contains Bob:", found)
	}

	fmt.Println("\n9. FULL BINARY TREE")
	var tree ds.FullBinaryTree
	tree.Insert("A")
	tree.Insert("B")
	tree.Insert("C")

	fmt.Println("Inserted:", tree.Values())
	fmt.Println("Is full:", tree.IsFull())
	fmt.Println("Contains B:", tree.Contains("B"))
	fmt.Println("Contains X:", tree.Contains("X"))

	fmt.Println("\n10. TEXT SERIALIZATION (JSON)")
	file, err := os.Create("demo-go.json")
	must(err)
	must(ds.SaveObject(file, a.Values()))
	must(file.Close())

	file, err = os.Open("demo-go.json")
	must(err)

	var restored ds.Array[string]
	must(ds.LoadObject(file, restored.Push))
	must(file.Close())

	fmt.Println("Original:", a.Values())
	fmt.Println("Restored:", restored.Values())
	fmt.Println("Round-trip successful:",
		reflect.DeepEqual(a.Values(), restored.Values()))

	fmt.Println("\n11. BINARY SERIALIZATION (GOB)")
	file, err = os.Create("demo-go.bin")
	must(err)
	must(ds.SaveBinaryObject(file, a.Values()))
	must(file.Close())

	file, err = os.Open("demo-go.bin")
	must(err)

	var binaryRestored ds.Array[string]
	must(ds.LoadBinaryObject(file, binaryRestored.Push))
	must(file.Close())

	fmt.Println("Original:", a.Values())
	fmt.Println("Restored:", binaryRestored.Values())
	fmt.Println("Round-trip successful:",
		reflect.DeepEqual(a.Values(), binaryRestored.Values()))
}
