package main

import (
	"fmt"
)

type Stack[T any] []T

func NewStack[T any]() *Stack[T] {
	return &Stack[T]{}
}

func NewIntStack() *Stack[int] {
	return &Stack[int]{}
}

func FromIntStack(si []int) *Stack[int] {
	stack := NewIntStack()
	for _, val := range si {
		*stack = append(*stack, val)
	}
	return stack
}

func (s *Stack[T]) Push(v T) {
	*s = append([]T(*s), v)
}

func (s *Stack[T]) Pop() T {
	n := len(*s)
	return []T(*s)[n-1]
}

func (s *Stack[T]) Remove(i int) error {
	n := len(*s)
	if i > n-1 {
		return fmt.Errorf("%d is greater than the slice's length: %d", i, n)
	}

	j := i
	for _, val := range (*s)[i+1:] {
		(*s)[j] = val
		j++
	}
	*s = (*s)[:n-1]
	return nil
}

func main() {
}

func Equal[T comparable](x, y []T) bool {
	if len(x) != len(y) {
		return false
	}

	for i := range len(x) {
		if x[i] != y[i] {
			return false
		}
	}

	return true
}
