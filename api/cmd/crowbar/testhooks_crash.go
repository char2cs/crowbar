//go:build testhooks

package main

import (
	"context"
	"errors"
	"sync"

	"github.com/char2cs/crowbar/api/internal"
)

var errCrashUnbound = errors.New("extension host is not running")

type crashPort struct {
	guard sync.Mutex
	run   func(ctx context.Context, id string) error
}

func newHookCrash() hookCrash {
	return &crashPort{}
}

func (p *crashPort) bind(
	run func(ctx context.Context, id string) error,
) {
	p.guard.Lock()
	defer p.guard.Unlock()
	p.run = run
}

func (p *crashPort) crash(
	ctx context.Context,
	id string,
) error {
	p.guard.Lock()
	run := p.run
	p.guard.Unlock()
	if run == nil {
		return errCrashUnbound
	}
	return run(ctx, id)
}

func crashOptions(
	crash hookCrash,
) []internal.Option {
	return []internal.Option{internal.WithExtensionCrash(crash.bind)}
}
