package chat

import (
	"container/list"
	"sync"
)

type Table interface {
	Acquire(
		chatID string,
	) (
		*Writer,
		func(),
	)
}

type table struct {
	limit int

	mu   sync.Mutex
	held map[string]*Writer
	idle *list.List
}

func NewTable(
	limit int,
) Table {
	return &table{limit: limit, held: map[string]*Writer{}, idle: list.New()}
}

func (t *table) Acquire(
	chatID string,
) (
	writer *Writer,
	release func(),
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	writer, ok := t.held[chatID]
	if !ok {
		writer = &Writer{id: chatID}
		t.held[chatID] = writer
	}
	if writer.idle != nil {
		t.idle.Remove(writer.idle)
		writer.idle = nil
	}
	writer.users++
	return writer, func() { t.release(writer) }
}

func (t *table) release(
	writer *Writer,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	writer.users--
	if writer.users > 0 || writer.changed != nil {
		return
	}
	if writer.State == nil {
		delete(t.held, writer.id)
		return
	}
	writer.idle = t.idle.PushFront(writer)
	t.evict()
}

func (t *table) evict() {
	for t.idle.Len() > t.limit {
		oldest, ok := t.idle.Remove(t.idle.Back()).(*Writer)
		if ok {
			delete(t.held, oldest.id)
		}
	}
}
