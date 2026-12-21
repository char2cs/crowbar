package desktop

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/proc"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/wire"
)

const opQuit = "quit"

type Instance struct {
	mu      sync.RWMutex
	start   func(ctx context.Context) (*proc.Child, wire.Connection, error)
	process *proc.Child
	conn    wire.Connection
	wait    time.Duration
	release func() error
}

func OpenInstance(
	ctx context.Context,
	start func(ctx context.Context) (*proc.Child, wire.Connection, error),
	wait time.Duration,
	release func() error,
) (
	instance *Instance,
	err error,
) {
	process, conn, err := start(ctx)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("open shell: %w", err), release())
	}
	return &Instance{start: start, process: process, conn: conn, wait: wait, release: release}, nil
}

func (i *Instance) Call(
	ctx context.Context,
	op string,
	fields map[string]any,
) (
	wire.Reply,
	error,
) {
	i.mu.RLock()
	conn := i.conn
	i.mu.RUnlock()
	return conn.Call(ctx, op, fields)
}

func (i *Instance) Restart(
	ctx context.Context,
) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if err := i.quit(ctx); err != nil {
		return fmt.Errorf("restart shell: quit: %w", err)
	}
	process, conn, err := i.start(ctx)
	if err != nil {
		return fmt.Errorf("restart shell: %w", err)
	}
	i.process, i.conn = process, conn
	return nil
}

func (i *Instance) Stop(
	ctx context.Context,
) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	return errors.Join(i.quit(ctx), i.release())
}

func (i *Instance) quit(
	ctx context.Context,
) error {
	_, quitErr := i.conn.Call(ctx, opQuit, nil)
	closeErr := i.conn.Close()
	waitCtx, cancel := context.WithTimeout(ctx, i.wait)
	defer cancel()
	if waitErr := i.process.Wait(waitCtx); waitErr != nil {
		return errors.Join(quitErr, waitErr, i.process.Kill(), closeErr)
	}
	return closeErr
}
