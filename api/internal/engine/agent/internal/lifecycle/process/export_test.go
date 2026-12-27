package process

import (
	"context"
	"fmt"
	"sync"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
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

type FakeExits struct {
	Reconciled []string
	Unheld     []string
	Reason     string
	OnUnheld   func(runnerID string)
}

func (e *FakeExits) Reconcile(
	_ context.Context,
	runnerID string,
) string {
	e.Reconciled = append(e.Reconciled, runnerID)
	return e.Reason
}

func (e *FakeExits) EndUnheld(
	_ context.Context,
	runnerID string,
) {
	e.Unheld = append(e.Unheld, runnerID)
	if e.OnUnheld != nil {
		e.OnUnheld(runnerID)
	}
}

func (e *FakeExits) OnExit(
	_ string,
	_ string,
	_ string,
	_ runnerexit.ResumeWatch,
) (
	onExit func(int, string),
) {
	return func(
		_ int,
		_ string,
	) {
	}
}

func NewConns() registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]] {
	return registry.NewConns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]()
}
