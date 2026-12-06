package codex

import (
	"encoding/json"
	"sync"
)

type calls struct {
	mu      sync.Mutex
	last    int64
	waiting map[int64]chan json.RawMessage
}

func newCalls() *calls {
	return &calls{waiting: map[int64]chan json.RawMessage{}}
}

func (c *calls) reserve() (
	id int64,
	answer <-chan json.RawMessage,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.last++
	channel := make(chan json.RawMessage, 1)
	c.waiting[c.last] = channel
	return c.last, channel
}

func (c *calls) resolve(
	id int64,
	result json.RawMessage,
) {
	c.mu.Lock()
	channel := c.waiting[id]
	delete(c.waiting, id)
	c.mu.Unlock()
	if channel != nil {
		channel <- result
	}
}

func (c *calls) release(
	id int64,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.waiting, id)
}
