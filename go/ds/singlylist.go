package ds

import (
	"errors"
	"reflect"
)

var (
	ErrListEmpty    = errors.New("list is empty")
	ErrListTarget   = errors.New("list value not found")
	ErrListNeighbor = errors.New("no adjacent list element")
	ErrListIndex    = errors.New("invalid list index")
)

type snode[T any] struct {
	value T
	next  *snode[T]
}

// SinglyList — односвязный список (с указателем на хвост).
type SinglyList[T any] struct {
	head, tail *snode[T]
	count      int
}

// PushBack добавляет элемент в конец списка за O(1).
func (l *SinglyList[T]) PushBack(v T) {
	n := &snode[T]{value: v}
	if l.head == nil {
		l.head = n
	} else {
		l.tail.next = n
	}
	l.tail = n
	l.count++
}

// PushFront добавляет элемент в начало списка за O(1).
func (l *SinglyList[T]) PushFront(v T) {
	n := &snode[T]{value: v, next: l.head}
	l.head = n
	if l.tail == nil {
		l.tail = n
	}
	l.count++
}

// Find возвращает указатель на первый элемент, для которого match вернул true.
// Через указатель значение можно изменить на месте.
func (l *SinglyList[T]) Find(match func(*T) bool) *T {
	for n := l.head; n != nil; n = n.next {
		if match(&n.value) {
			return &n.value
		}
	}
	return nil
}

// RemoveFirst удаляет первый подходящий элемент; возвращает true, если он найден.
func (l *SinglyList[T]) RemoveFirst(match func(*T) bool) bool {
	var prev *snode[T]
	for n := l.head; n != nil; prev, n = n, n.next {
		if !match(&n.value) {
			continue
		}
		if prev == nil {
			l.head = n.next
		} else {
			prev.next = n.next
		}
		if n == l.tail {
			l.tail = prev
		}
		l.count--
		return true
	}
	return false
}

// Each вызывает f для каждого элемента по порядку.
func (l *SinglyList[T]) Each(f func(*T)) {
	for n := l.head; n != nil; n = n.next {
		f(&n.value)
	}
}

// Len возвращает количество элементов.
func (l *SinglyList[T]) Len() int {
	return l.count
}

// InsertBefore вставляет значение перед первым вхождением target.
func (l *SinglyList[T]) InsertBefore(target, value T) error {
	var prev *snode[T]
	for n := l.head; n != nil; prev, n = n, n.next {
		if !reflect.DeepEqual(n.value, target) {
			continue
		}
		if prev == nil {
			l.PushFront(value)
		} else {
			prev.next = &snode[T]{value: value, next: n}
			l.count++
		}
		return nil
	}
	return ErrListTarget
}

// InsertAfter вставляет значение после первого вхождения target.
func (l *SinglyList[T]) InsertAfter(target, value T) error {
	for n := l.head; n != nil; n = n.next {
		if !reflect.DeepEqual(n.value, target) {
			continue
		}
		if n == l.tail {
			l.PushBack(value)
		} else {
			n.next = &snode[T]{value: value, next: n.next}
			l.count++
		}
		return nil
	}
	return ErrListTarget
}

func (l *SinglyList[T]) RemoveFront() error {
	if l.head == nil {
		return ErrListEmpty
	}
	l.head = l.head.next
	l.count--
	if l.head == nil {
		l.tail = nil
	}
	return nil
}

func (l *SinglyList[T]) RemoveBack() error {
	if l.head == nil {
		return ErrListEmpty
	}
	if l.head == l.tail {
		return l.RemoveFront()
	}
	n := l.head
	for n.next != l.tail {
		n = n.next
	}
	n.next = nil
	l.tail = n
	l.count--
	return nil
}

func (l *SinglyList[T]) RemoveValue(value T) error {
	if !l.RemoveFirst(func(v *T) bool { return reflect.DeepEqual(*v, value) }) {
		return ErrListTarget
	}
	return nil
}

func (l *SinglyList[T]) RemoveBefore(target T) error {
	var before, prev *snode[T]
	for n := l.head; n != nil; before, prev, n = prev, n, n.next {
		if !reflect.DeepEqual(n.value, target) {
			continue
		}
		if prev == nil {
			return ErrListNeighbor
		}
		if before == nil {
			return l.RemoveFront()
		}
		before.next = n
		l.count--
		return nil
	}
	return ErrListTarget
}

func (l *SinglyList[T]) RemoveAfter(target T) error {
	for n := l.head; n != nil; n = n.next {
		if !reflect.DeepEqual(n.value, target) {
			continue
		}
		if n.next == nil {
			return ErrListNeighbor
		}
		n.next = n.next.next
		if n.next == nil {
			l.tail = n
		}
		l.count--
		return nil
	}
	return ErrListTarget
}

func (l *SinglyList[T]) Contains(value T) bool {
	return l.Find(func(v *T) bool { return reflect.DeepEqual(*v, value) }) != nil
}

func (l *SinglyList[T]) Get(index int) (T, error) {
	if index < 0 || index >= l.count {
		var zero T
		return zero, ErrListIndex
	}
	n := l.head
	for i := 0; i < index; i++ {
		n = n.next
	}
	return n.value, nil
}
