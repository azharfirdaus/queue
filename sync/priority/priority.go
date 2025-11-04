package blocking

import (
	"github.com/azharfirdaus/queue"
)

type Compare[T any] func(a T, b T) bool

type PrioritySliceQueue[T any] struct {
	queue   []T
	compare Compare[T]
}

func EmptyPrioritySliceQueueNew[T any](compare func(a T, b T) bool) queue.Queue[T] {
	return &PrioritySliceQueue[T]{
		queue:   make([]T, 0),
		compare: compare,
	}
}

func SlicePriorityQueueNew[T any](compare func(a T, b T) bool, elements ...T) queue.Queue[T] {
	q := &PrioritySliceQueue[T]{
		compare: compare,
		queue:   elements,
	}

	heapify(q)
	return q
}

func heapify[T any](s *PrioritySliceQueue[T]) {
	for i := len(s.queue) - 1; i >= 0; i-- {
		heapifyDown(s, i)
	}
}

func (s *PrioritySliceQueue[T]) Enqueue(e T) {
	previousSize := len(s.queue)
	s.queue = append(s.queue, e)
	heapifyUp(s, previousSize)
}

func heapifyUp[T any](s *PrioritySliceQueue[T], nodeIndex int) {
	if nodeIndex > 0 {
		parentIndex := nodeIndex / 2
		if s.compare(s.queue[nodeIndex], s.queue[parentIndex]) {
			s.queue[nodeIndex], s.queue[parentIndex] = s.queue[parentIndex], s.queue[nodeIndex]
		}
		heapifyUp(s, parentIndex)
	}
}

func (s *PrioritySliceQueue[T]) Dequeue() *T {
	if len(s.queue) == 0 {
		return nil
	}
	result := s.queue[0]
	s.queue[0] = s.queue[len(s.queue)-1]
	s.queue = s.queue[:len(s.queue)-1]
	heapifyDown(s, 0)
	return &result
}

func heapifyDown[T any](s *PrioritySliceQueue[T], parentIndex int) {
	if parentIndex < len(s.queue) {
		leftIndex := (2 * parentIndex) + 1  // index of left child
		rightIndex := (2 * parentIndex) + 2 // index of right child

		if rightIndex < len(s.queue) {
			if s.compare(s.queue[leftIndex], s.queue[parentIndex]) &&
				s.compare(s.queue[leftIndex], s.queue[rightIndex]) {
				s.queue[parentIndex], s.queue[leftIndex] = s.queue[leftIndex], s.queue[parentIndex]
				heapifyDown(s, leftIndex)
			} else if s.compare(s.queue[rightIndex], s.queue[parentIndex]) &&
				s.compare(s.queue[rightIndex], s.queue[leftIndex]) {
				s.queue[parentIndex], s.queue[rightIndex] = s.queue[rightIndex], s.queue[parentIndex]
				heapifyDown(s, rightIndex)
			}
		} else if leftIndex < len(s.queue) {
			if s.compare(s.queue[leftIndex], s.queue[parentIndex]) {
				s.queue[parentIndex], s.queue[leftIndex] = s.queue[leftIndex], s.queue[parentIndex]
				heapifyDown(s, leftIndex)
			}
		}
	}
}

func (s *PrioritySliceQueue[T]) Peek() *T {
	if len(s.queue) == 0 {
		return nil
	}
	first := s.queue[0]
	return &first
}

func (s *PrioritySliceQueue[T]) IsEmpty() bool {
	return len(s.queue) == 0
}

func (s *PrioritySliceQueue[T]) Size() int {
	return len(s.queue)
}
