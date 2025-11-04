package blocking

import "github.com/azharfirdaus/queue"

type SliceQueue[T any] struct {
	queue []T
}

func EmptySliceQueueNew[T any](elements ...T) queue.Queue[T] {
	return &SliceQueue[T]{
		queue: make([]T, 0),
	}
}

func SliceQueueNew[T any](elements ...T) queue.Queue[T] {
	return &SliceQueue[T]{
		queue: elements,
	}
}

func (s *SliceQueue[T]) Enqueue(e T) {
	s.queue = append(s.queue, e)
}

func (s *SliceQueue[T]) Dequeue() *T {
	if len(s.queue) == 0 {
		return nil
	}
	first := s.queue[0]
	s.queue = s.queue[1:]
	return &first
}

func (s *SliceQueue[T]) Peek() *T {
	if len(s.queue) == 0 {
		return nil
	}
	first := s.queue[0]
	return &first
}

func (s *SliceQueue[T]) IsEmpty() bool {
	return len(s.queue) == 0
}

func (s *SliceQueue[T]) Size() int {
	return len(s.queue)
}
