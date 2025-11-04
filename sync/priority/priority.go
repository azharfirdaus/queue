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
	queue := &PrioritySliceQueue[T]{
		compare: compare,
	}

	for _, element := range elements {
		queue.Enqueue(element)
	}

	return queue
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

func heapifyDown[T any](s *PrioritySliceQueue[T], nodeIndex int) {
	if nodeIndex < len(s.queue) {
		leftChildNode := (2 * nodeIndex) + 1
		rightChildNode := (2 * nodeIndex) + 2
		if leftChildNode < len(s.queue) && s.compare(s.queue[leftChildNode], s.queue[nodeIndex]) {
			s.queue[nodeIndex], s.queue[leftChildNode] = s.queue[leftChildNode], s.queue[nodeIndex]
			heapifyDown(s, leftChildNode)
		} else if rightChildNode < len(s.queue) && s.compare(s.queue[rightChildNode], s.queue[nodeIndex]) {
			s.queue[nodeIndex], s.queue[rightChildNode] = s.queue[rightChildNode], s.queue[nodeIndex]
			heapifyDown(s, rightChildNode)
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
