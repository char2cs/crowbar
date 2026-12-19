package threadfix

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/thread"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/threadplan"
	"github.com/char2cs/crowbar/api/internal/core/home"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type recordedThreads struct {
	Threads  map[domainthread.ID]threadplan.Write
	Puts     []string
	FailAt   domainthread.ID
	FailOnce bool
	Closed   int
}

func (r *recordedThreads) Open(
	context.Context,
	home.Home,
) (
	thread.Session,
	error,
) {
	return r, nil
}

func (r *recordedThreads) PutThread(
	_ context.Context,
	write threadplan.Write,
) error {
	id := write.Record.ID
	if r.FailOnce && r.FailAt == id {
		r.FailOnce = false
		return ErrThreadRefused
	}
	r.Puts = append(r.Puts, id.String())
	r.Threads[id] = write
	return nil
}

func (r *recordedThreads) Close() error {
	r.Closed++
	return nil
}
