package export_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/export"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/stretchr/testify/require"
)

type fakeInstance struct {
	Calls   []recordedCall
	Results []any
	Err     error
	Inspect func(Ctx context.Context)
}

func (f *fakeInstance) Call(
	ctx context.Context,
	export string,
	args ...any,
) (
	results []any,
	err error,
) {
	call := recordedCall{Export: export, Args: args}
	call.Bound, call.WasBound = bound.Bound(ctx)
	call.Deadline, call.HasLimit = ctx.Deadline()
	f.Calls = append(f.Calls, call)
	if f.Inspect != nil {
		f.Inspect(ctx)
	}
	return f.Results, f.Err
}

func (f *fakeInstance) Usage() runtime.Usage { return runtime.Usage{} }

func (f *fakeInstance) Close(context.Context) error { return nil }

func NewExports(
	instance *fakeInstance,
) export.Exports {
	return NewContract().Exports(instance)
}

type recordedCall struct {
	Export   string
	Args     []any
	Bound    model.Context
	WasBound bool
	Deadline time.Time
	HasLimit bool
}

func UserContext(
	t *testing.T,
) model.Context {
	t.Helper()
	return NewContract().Action(SampleCall(), domain.UserOrigin())
}

func WiredArg(
	t *testing.T,
	call recordedCall,
	index int,
) runtime.Context {
	t.Helper()
	wired, isContext := call.Args[index].(runtime.Context)
	require.True(t, isContext)
	return wired
}

func Epoch() time.Time {
	return time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
}

func NewFixedClock(
	at time.Time,
) fixedClock {
	return fixedClock{at: at}
}

type fixedClock struct{ at time.Time }

func (c fixedClock) Now() time.Time { return c.at }

func NewContract() contract.Contract {
	return contract.New(NewFixedClock(Epoch()), NewMemoryLedger())
}

func SampleCall() scope.Call {
	return scope.Call{
		Scope: scope.Scope{
			HostID:      "host",
			SpaceID:     "space-1",
			SpaceRoot:   "/work",
			FolderID:    "folder-1",
			FolderKey:   "repo:/a",
			ThreadID:    "thread-1",
			OwnedFolder: "repo:/",
			Cwd:         "/work/a",
			TraceID:     "trace-1",
		},
		IdempotencyKey: "key-1",
	}
}

type memoryLedger struct {
	Entries map[keyed.Key]remembered
}

func (l *memoryLedger) Replay(
	_ context.Context,
	key keyed.Key,
	args []byte,
) (
	result []byte,
	found bool,
	err error,
) {
	entry, ok := l.Entries[key]
	if !ok {
		return nil, false, nil
	}
	if !bytes.Equal(entry.Args, args) {
		return nil, false, fault.Invalid{Reason: "replay diverged"}
	}
	return entry.Result, true, nil
}

func (l *memoryLedger) Remember(
	_ context.Context,
	key keyed.Key,
	args []byte,
	result []byte,
) error {
	l.Entries[key] = remembered{Args: args, Result: result}
	return nil
}

func NewMemoryLedger() *memoryLedger {
	return &memoryLedger{Entries: map[keyed.Key]remembered{}}
}

type remembered struct {
	Args   []byte
	Result []byte
}
