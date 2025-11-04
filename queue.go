package queue

type Queue[T any] interface {
	Enqueue(e T)
	Dequeue() *T
	Peek() *T
	IsEmpty() bool
	Size() int
}
