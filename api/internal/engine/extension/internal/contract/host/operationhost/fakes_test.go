package operationhost_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/stretchr/testify/require"
)

func AssertErr(
	text string,
) error {
	return plainError(text)
}

const CallKey domain.IdempotencyKey = "call-1"

const GitOwner domain.ExtensionID = "git"

type plainError string

func (e plainError) Error() string { return string(e) }

const SpaceID = "space-1"

func FailedWith[O any](
	t *testing.T,
	result runtime.Result[O, runtime.Error],
) runtime.Error {
	t.Helper()
	require.True(t, result.Failed, "the call should have failed")
	return result.Err
}

const RigFolderKey = "wt:/a"

const RigThread domain.ThreadID = "thread-9"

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
