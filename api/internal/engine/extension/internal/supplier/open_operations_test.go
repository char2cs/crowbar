package supplier_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainop "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/supplier"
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
	ledger supplier.Ledger,
	owner extension.ID,
) string {
	t.Helper()
	id, err := ledger.Starter.Start(t.Context(), owner, "space", "demo.job", "job", "", "", origin.User())
	require.NoError(t, err)
	return id
}

func TestLedger_Start(t *testing.T) {
	ledger := supplier.NewLedger(starter{err: errStart}, &finisher{})

	id, err := ledger.Starter.Start(t.Context(), "demo", "space", "demo.job", "job", "", "", origin.User())

	require.ErrorIs(t, err, errStart)
	require.Empty(t, id)
	require.Empty(t, ledger.Ending.Take("demo"))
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
			ledger := supplier.NewLedger(starter{next: "op-1"}, done)
			start(t, ledger, "demo")

			require.NoError(t, ledger.Ending.End(t.Context(), tc.endOwner, "Demo"))

			require.Equal(t, tc.wantFailed, done.failed)
		})
	}
}

func succeed(
	ctx context.Context,
	ledger supplier.Ledger,
) error {
	return ledger.Finisher.Succeed(ctx, "op-1", "done")
}

func fail(
	ctx context.Context,
	ledger supplier.Ledger,
) error {
	return ledger.Finisher.Fail(ctx, "op-1", "broke")
}

func TestLedger_SettlingReleasesTheOperation(t *testing.T) {
	tests := []struct {
		name   string
		settle func(ctx context.Context, ledger supplier.Ledger) error
	}{
		{name: "succeeded", settle: succeed},
		{name: "failed", settle: fail},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			done := &finisher{}
			ledger := supplier.NewLedger(starter{next: "op-1"}, done)
			start(t, ledger, "demo")

			require.NoError(t, tc.settle(t.Context(), ledger))

			require.Empty(t, ledger.Ending.Take("demo"))
		})
	}
}

func TestLedger_TakeEmptiesTheOwner(t *testing.T) {
	ledger := supplier.NewLedger(starter{next: "op-1"}, &finisher{})
	start(t, ledger, "demo")

	first := ledger.Ending.Take("demo")
	second := ledger.Ending.Take("demo")

	require.True(t, slices.Equal([]string{"op-1"}, first))
	require.Empty(t, second)
}
