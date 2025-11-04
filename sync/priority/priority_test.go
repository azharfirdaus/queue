package blocking

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var MaxPriority = func(a int, b int) bool {
	return a >= b
}

var MinPriority = func(a int, b int) bool {
	return a <= b
}

func TestSlicePriorityQueueNew(t *testing.T) {
	queue := SlicePriorityQueueNew(MinPriority, 100, 100, 20, 10, 1, 1)
	assert.Equal(t, 6, queue.Size())

	assert.Equal(t, 1, *queue.Dequeue())
	assert.Equal(t, 1, *queue.Dequeue())
	assert.Equal(t, 10, *queue.Dequeue())
	assert.Equal(t, 20, *queue.Dequeue())
	assert.Equal(t, 100, *queue.Dequeue())
	assert.Equal(t, 100, *queue.Dequeue())
}

func TestEnqueue(t *testing.T) {
	queue := EmptyPrioritySliceQueueNew(MaxPriority)
	assert.NotNil(t, queue)

	queue.Enqueue(10)
	queue.Enqueue(5)
	queue.Enqueue(1)
	queue.Enqueue(10)
	queue.Enqueue(30)
	queue.Enqueue(30)
	assert.Equal(t, 6, queue.Size())
}

func TestDequeue(t *testing.T) {
	queue := EmptyPrioritySliceQueueNew(MaxPriority)
	assert.NotNil(t, queue)

	queue.Enqueue(10)
	queue.Enqueue(5)
	queue.Enqueue(1)
	queue.Enqueue(10)
	queue.Enqueue(30)
	queue.Enqueue(30)

	assert.Equal(t, 30, *queue.Dequeue())
	assert.Equal(t, 30, *queue.Dequeue())
	assert.Equal(t, 10, *queue.Dequeue())
	assert.Equal(t, 10, *queue.Dequeue())
	assert.Equal(t, 5, *queue.Dequeue())
	assert.Equal(t, 1, *queue.Dequeue())
}
