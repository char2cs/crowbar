package operation_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/require"

	domainop "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/operation"
)

var errStart = errors.New("start failed")

type starter struct {
	next string
	err  error
}

func (s starter) Start(
	_ context.Context,
	_ extension.ID,
	_ string,
	_ domainop.Kind,
	_ string,
	_ model.FolderKey,
	_ thread.ID,
	_ origin.Origin,
) (
	string,
	error,
) {
	return s.next, s.err
}

type finisher struct {
	mu      sync.Mutex
	failed  map[string]string
	succeed []string
}

func (f *finisher) Succeed(
	_ context.Context,
	id string,
	_ string,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.succeed = append(f.succeed, id)
	return nil
}

func (f *finisher) Fail(
	_ context.Context,
	id string,
	reason string,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failed == nil {
		f.failed = map[string]string{}
	}
	f.failed[id] = reason
	return nil
}

func start(
	t *testing.T,
	ledger *operation.Ledger,
	owner extension.ID,
) string {
	t.Helper()
	id, err := ledger.Start(t.Context(), owner, "space", "demo.job", "job", "", "", origin.UserOrigin())
	require.NoError(t, err)
	return id
}

func TestLedger_Start(t *testing.T) {
	ledger := operation.NewLedger(starter{err: errStart}, &finisher{})

	id, err := ledger.Start(t.Context(), "demo", "space", "demo.job", "job", "", "", origin.UserOrigin())

	require.ErrorIs(t, err, errStart)
	require.Empty(t, id)
	require.Empty(t, ledger.Take("demo"))
}

func TestLedger_End(t *testing.T) {
	tests := []struct {
		name       string
		endOwner   extension.ID
		wantFailed map[string]string
	}{
		{name: "an operation of the owner is failed as off", endOwner: "demo", wantFailed: map[string]string{"op-1": "Demo is off"}},
		{name: "an operation of another owner keeps running", endOwner: "other"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			done := &finisher{}
			ledger := operation.NewLedger(starter{next: "op-1"}, done)
			start(t, ledger, "demo")

			require.NoError(t, ledger.End(t.Context(), tc.endOwner, "Demo"))

			require.Equal(t, tc.wantFailed, done.failed)
		})
	}
}

func succeed(
	ctx context.Context,
	ledger *operation.Ledger,
) error {
	return ledger.Succeed(ctx, "op-1", "done")
}

func fail(
	ctx context.Context,
	ledger *operation.Ledger,
) error {
	return ledger.Fail(ctx, "op-1", "broke")
}

func TestLedger_SettlingReleasesTheOperation(t *testing.T) {
	tests := []struct {
		name   string
		settle func(ctx context.Context, ledger *operation.Ledger) error
	}{
		{name: "succeeded", settle: succeed},
		{name: "failed", settle: fail},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			done := &finisher{}
			ledger := operation.NewLedger(starter{next: "op-1"}, done)
			start(t, ledger, "demo")

			require.NoError(t, tc.settle(t.Context(), ledger))

			require.Empty(t, ledger.Take("demo"))
		})
	}
}

func TestLedger_TakeEmptiesTheOwner(t *testing.T) {
	ledger := operation.NewLedger(starter{next: "op-1"}, &finisher{})
	start(t, ledger, "demo")

	first := ledger.Take("demo")
	second := ledger.Take("demo")

	require.True(t, slices.Equal([]string{"op-1"}, first))
	require.Empty(t, second)
}
