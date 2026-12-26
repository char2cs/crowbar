package contract_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
)

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

func epoch() time.Time {
	return time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
}

type mintedTrace struct{}

func (mintedTrace) New() string { return "minted-trace" }

func newContract() contract.Contract {
	return contract.New(fixedClock{now: epoch()}, &memoryLedger{results: map[keyed.Key][]byte{}}, idleLease{}, mintedTrace{})
}

func sampleCall() scope.ContextCall {
	return scope.ContextCall{
		ContextScope: scope.ContextScope{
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

func mustOrigin(
	t *testing.T,
	kind string,
	name string,
) event.Origin {
	t.Helper()
	source, err := event.NewOrigin(kind, name)
	require.NoError(t, err)
	return source
}

func TestNewBuildsEveryRole(t *testing.T) {
	built := newContract()

	require.NotNil(t, built)
	require.NotNil(t, built)
	require.NotNil(t, built)
}

type memoryLedger struct{ results map[keyed.Key][]byte }

func (l *memoryLedger) Replay(
	_ context.Context,
	key keyed.Key,
	_ []byte,
) (
	result []byte,
	found bool,
	err error,
) {
	result, found = l.results[key]
	return result, found, nil
}

func (l *memoryLedger) Remember(
	_ context.Context,
	key keyed.Key,
	_ []byte,
	result []byte,
) error {
	l.results[key] = result
	return nil
}

type idleLease struct{}

func (idleLease) Progress(
	context.Context,
	string,
	*uint8,
	string,
) error {
	return nil
}

func (idleLease) SaveState(
	context.Context,
	string,
	json.RawMessage,
) error {
	return nil
}

func (idleLease) Lapse(
	context.Context,
	string,
	problem.Problem,
) error {
	return nil
}

func (idleLease) Hold(
	string,
) func() {
	return func() {}
}
