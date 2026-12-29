package terminal

import (
	"context"
	"slices"
	"strings"
	"sync"
)

type backlog struct {
	mutex   sync.Mutex
	lines   []string
	ended   bool
	changed chan struct{}
}

func newBacklog() *backlog {
	return &backlog{changed: make(chan struct{})}
}

func (b *backlog) push(
	line string,
) {
	b.change(func() { b.lines = append(b.lines, strings.TrimSpace(line)) })
}

func (b *backlog) end() {
	b.change(func() { b.ended = true })
}

func (b *backlog) change(
	apply func(),
) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	apply()
	close(b.changed)
	b.changed = make(chan struct{})
}

func (b *backlog) next(
	ctx context.Context,
) (
	line string,
	ok bool,
) {
	err := b.await(ctx, readable)
	if err != nil {
		return "", false
	}
	return b.takeIf(anyLine)
}

func (b *backlog) takeIf(
	wanted func(line string) bool,
) (
	line string,
	ok bool,
) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	if len(b.lines) == 0 || !wanted(b.lines[0]) {
		return "", false
	}
	line, b.lines = b.lines[0], b.lines[1:]
	return line, true
}

func (b *backlog) await(
	ctx context.Context,
	met func(held *backlog) bool,
) error {
	for {
		b.mutex.Lock()
		done, changed := met(b), b.changed
		b.mutex.Unlock()
		if done && ctx.Err() == nil {
			return nil
		}
		select {
		case <-changed:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (b *backlog) waiting() bool {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return len(b.lines) > 0
}

func readable(
	held *backlog,
) bool {
	return len(held.lines) > 0 || held.ended
}

func holds(
	words string,
) func(held *backlog) bool {
	return func(held *backlog) bool {
		return slices.ContainsFunc(held.lines, func(line string) bool { return strings.Contains(line, words) })
	}
}
