package abandon

import (
	"context"
	"fmt"
	"sync"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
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
	owner domainterminal.Owner,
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
	f.Created = append(f.Created, fmt.Sprint(owner.SpaceID, argv))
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

func NewConns() registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]] {
	return registry.NewConns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]()
}

type FakeDirs struct {
	Created []string
	Reaped  []string
	Err     error
}

func (d *FakeDirs) Create(
	dir string,
) error {
	d.Created = append(d.Created, dir)
	return d.Err
}

func (d *FakeDirs) Reap(
	_ context.Context,
	_ string,
	dir string,
) {
	d.Reaped = append(d.Reaped, dir)
}

type FakeInjections struct {
	Recorded map[string][]string
	Forgot   []string
}

func (i *FakeInjections) Record(
	runnerID string,
	documents ...string,
) {
	if i.Recorded == nil {
		i.Recorded = map[string][]string{}
	}
	i.Recorded[runnerID] = append(i.Recorded[runnerID], documents...)
}

func (i *FakeInjections) Forget(
	runnerID string,
) {
	i.Forgot = append(i.Forgot, runnerID)
}
