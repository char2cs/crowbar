package threadcorpus

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

var ErrThreadRefused = errors.New("destination refused the thread")

type RecordedThreads struct {
	Threads  map[domainthread.ID]intake.ThreadWrite
	Puts     []string
	FailAt   domainthread.ID
	FailOnce bool
	Closed   int
}

func (r *RecordedThreads) Open(
	context.Context,
	home.Home,
) (
	interface {
		PutThread(
			ctx context.Context,
			write intake.ThreadWrite,
		) error
		Close() error
	},
	error,
) {
	return r, nil
}

func (r *RecordedThreads) PutThread(
	_ context.Context,
	write intake.ThreadWrite,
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

func (r *RecordedThreads) Close() error {
	r.Closed++
	return nil
}

func NewRecordedThreads() *RecordedThreads {
	return &RecordedThreads{Threads: map[domainthread.ID]intake.ThreadWrite{}}
}
