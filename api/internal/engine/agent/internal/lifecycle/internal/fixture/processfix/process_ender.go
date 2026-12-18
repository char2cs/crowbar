package processfix

import (
	"context"
	"fmt"
	"sync"
)

type FakeTerminal struct {
	mu        sync.Mutex
	Terminate []string
	Err       error
	OnExit    func(sessionID string)
	Created   []string
	CreateErr error
}

func (f *FakeTerminal) CreateCommand(
	_ context.Context,
	spaceID string,
	_ string,
	argv []string,
	_ []string,
	_ func(int, string),
) (
	string,
	error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Created = append(f.Created, fmt.Sprint(spaceID, argv))
	return "term-1", f.CreateErr
}

func (f *FakeTerminal) TerminateGraceful(
	_ context.Context,
	sessionID string,
) error {
	f.mu.Lock()
	f.Terminate = append(f.Terminate, sessionID)
	err, onExit := f.Err, f.OnExit
	f.mu.Unlock()
	if err == nil && onExit != nil {
		onExit(sessionID)
	}
	return err
}

func (f *FakeTerminal) Write(
	_ context.Context,
	_ string,
	_ []byte,
) error {
	return nil
}
