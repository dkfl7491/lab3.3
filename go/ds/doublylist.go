package ds

import "reflect"

// DNode — узел двусвязного списка. Наружу отдаётся «ручка» узла,
// чтобы удалять его за O(1), не разыскивая по значению.
type DNode[T any] struct {
	Value T
	prev  *DNode[T]
	next  *DNode[T]
}

// DoublyList — двусвязный список.
type DoublyList[T any] struct {
	head, tail *DNode[T]
	count      int
}

// PushBack добавляет элемент в конец и возвращает его узел.
func (l *DoublyList[T]) PushBack(v T) *DNode[T] {
	n := &DNode[T]{Value: v, prev: l.tail}
	if l.tail != nil {
		l.tail.next = n
	} else {
		l.head = n
	}
	l.tail = n
	l.count++
	return n
}

// PushFront добавляет элемент в начало и возвращает его узел.
func (l *DoublyList[T]) PushFront(v T) *DNode[T] {
	n := &DNode[T]{Value: v, next: l.head}
	if l.head != nil {
		l.head.prev = n
	} else {
		l.tail = n
	}
	l.head = n
	l.count++
	return n
}

// Front возвращает первый узел (nil, если список пуст).
func (l *DoublyList[T]) Front() *DNode[T] {
	return l.head
}

// Remove удаляет узел n, принадлежащий этому списку, за O(1).
func (l *DoublyList[T]) Remove(n *DNode[T]) {
	if n.prev != nil {
		n.prev.next = n.next
	} else {
		l.head = n.next
	}
	if n.next != nil {
		n.next.prev = n.prev
	} else {
		l.tail = n.prev
	}
	n.prev, n.next = nil, nil
	l.count--
}

// MoveToBack переносит узел n этого списка в конец за O(1).
func (l *DoublyList[T]) MoveToBack(n *DNode[T]) {
	if l.tail == n {
		return
	}
	l.Remove(n)
	n.prev = l.tail
	if l.tail != nil {
		l.tail.next = n
	} else {
		l.head = n
	}
	l.tail = n
	l.count++
}

// Len возвращает количество элементов.
func (l *DoublyList[T]) Len() int {
	return l.count
}

func (l *DoublyList[T]) findValue(value T) *DNode[T] {
	for n := l.head; n != nil; n = n.next {
		if reflect.DeepEqual(n.Value, value) {
			return n
		}
	}
	return nil
}

func (l *DoublyList[T]) InsertBefore(target, value T) error {
	n := l.findValue(target)
	if n == nil {
		return ErrListTarget
	}
	if n == l.head {
		l.PushFront(value)
	} else {
		added := &DNode[T]{Value: value, prev: n.prev, next: n}
		n.prev.next = added
		n.prev = added
		l.count++
	}
	return nil
}

func (l *DoublyList[T]) InsertAfter(target, value T) error {
	n := l.findValue(target)
	if n == nil {
		return ErrListTarget
	}
	if n == l.tail {
		l.PushBack(value)
	} else {
		added := &DNode[T]{Value: value, prev: n, next: n.next}
		n.next.prev = added
		n.next = added
		l.count++
	}
	return nil
}

func (l *DoublyList[T]) RemoveFront() error {
	if l.head == nil {
		return ErrListEmpty
	}
	l.Remove(l.head)
	return nil
}

func (l *DoublyList[T]) RemoveBack() error {
	if l.tail == nil {
		return ErrListEmpty
	}
	l.Remove(l.tail)
	return nil
}

func (l *DoublyList[T]) RemoveValue(value T) error {
	n := l.findValue(value)
	if n == nil {
		return ErrListTarget
	}
	l.Remove(n)
	return nil
}

func (l *DoublyList[T]) RemoveBefore(target T) error {
	n := l.findValue(target)
	if n == nil {
		return ErrListTarget
	}
	if n.prev == nil {
		return ErrListNeighbor
	}
	l.Remove(n.prev)
	return nil
}

func (l *DoublyList[T]) RemoveAfter(target T) error {
	n := l.findValue(target)
	if n == nil {
		return ErrListTarget
	}
	if n.next == nil {
		return ErrListNeighbor
	}
	l.Remove(n.next)
	return nil
}

func (l *DoublyList[T]) Contains(value T) bool {
	return l.findValue(value) != nil
}

func (l *DoublyList[T]) Get(index int) (T, error) {
	if index < 0 || index >= l.count {
		var zero T
		return zero, ErrListIndex
	}
	// Начинаем обход с ближайшего конца списка.
	if index < l.count/2 {
		n := l.head
		for i := 0; i < index; i++ {
			n = n.next
		}
		return n.Value, nil
	}
	n := l.tail
	for i := l.count - 1; i > index; i-- {
		n = n.prev
	}
	return n.Value, nil
}
