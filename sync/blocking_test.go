package blocking

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEmptySliceQueueNew(t *testing.T) {
	queue := EmptySliceQueueNew(1, 2, 3, 4)

	assert.NotNil(t, queue)
}

func TestSliceQueueNew(t *testing.T) {
	queue := SliceQueueNew(1, 2, 3, 4)

	assert.NotNil(t, queue)
}

func TestEnqueue(t *testing.T) {
	queue := SliceQueueNew(1, 2, 3, 4)
	assert.NotNil(t, queue)

	queue.Enqueue(5)
}

func TestDequeue(t *testing.T) {
	queue := SliceQueueNew(1, 2, 3, 4)
	assert.NotNil(t, queue)

	e := queue.Dequeue()
	assert.Equal(t, 1, *e)
}

func TestIsEmpty(t *testing.T) {
	queue := EmptySliceQueueNew(1)
	assert.NotNil(t, queue)
	assert.True(t, queue.IsEmpty())
}

func TestSize(t *testing.T) {
	queue := SliceQueueNew(1, 2, 3, 4)
	assert.NotNil(t, queue)
	assert.Equal(t, 4, queue.Size())

	queue.Enqueue(5)
	assert.Equal(t, 5, queue.Size())
}
