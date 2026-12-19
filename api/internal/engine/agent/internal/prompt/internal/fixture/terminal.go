package fixture

import (
	"context"
	"sync"
)

type Terminal struct {
	mu     sync.Mutex
	Writes []string
	Err    error
}

func (t *Terminal) CreateCommand(
	context.Context,
	string,
	string,
	[]string,
	[]string,
	func(int, string),
) (
	string,
	error,
) {
	return "", nil
}

func (t *Terminal) TerminateGraceful(
	context.Context,
	string,
) error {
	return nil
}

func (t *Terminal) Write(
	_ context.Context,
	_ string,
	data []byte,
) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Writes = append(t.Writes, string(data))
	return t.Err
}
