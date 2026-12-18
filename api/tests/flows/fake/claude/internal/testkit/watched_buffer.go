package testkit

import (
	"strings"
	"sync"
)

const HoldNotice = "[holding: this turn runs until it is stopped]"

type WatchedBuffer struct {
	mutex sync.Mutex
	text  strings.Builder
	Held  chan struct{}
	once  sync.Once
}

func NewWatchedBuffer() *WatchedBuffer {
	return &WatchedBuffer{Held: make(chan struct{})}
}

func (b *WatchedBuffer) Write(
	data []byte,
) (
	int,
	error,
) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.text.Write(data)
	if strings.Contains(b.text.String(), HoldNotice) {
		b.once.Do(func() { close(b.Held) })
	}
	return len(data), nil
}

func (b *WatchedBuffer) String() string {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.text.String()
}
