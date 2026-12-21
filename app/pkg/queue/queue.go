package queue

type Queue[T any] struct {
	data []T
}

func NewQueue[T any]() *Queue[T] {
	return &Queue[T]{
		data: make([]T, 0),
	}
}

func (q *Queue[T]) Push(item T) {
	q.data = append(q.data, item)
}

func (q *Queue[T]) Enqueue() (T, bool) {
	if len(q.data) > 0 {
		item := q.data[0]
		q.data = q.data[1:]

		return item, true
	}

	var zero T
	return zero, false
}

func (q *Queue[T]) Pop() (T, bool) {
	if len(q.data) == 0 {
		var zero T
		return zero, false
	}
	item := q.data[len(q.data)-1]
	q.data = q.data[:len(q.data)-1]
	return item, true
}

func (q *Queue[T]) IsEmpty() bool {
	return len(q.data) == 0
}
