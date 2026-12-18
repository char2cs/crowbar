package operation_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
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
	_ domain.ExtensionID,
	_ string,
	_ domainop.Kind,
	_ string,
	_ model.FolderKey,
	_ domain.ThreadID,
	_ domain.Origin,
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
	owner domain.ExtensionID,
) string {
	t.Helper()
	id, err := ledger.Start(t.Context(), owner, "space", "demo.job", "job", "", "", domain.UserOrigin())
	require.NoError(t, err)
	return id
}

func TestLedger_Start(t *testing.T) {
	ledger := operation.NewLedger(starter{err: errStart}, &finisher{})

	id, err := ledger.Start(t.Context(), "demo", "space", "demo.job", "job", "", "", domain.UserOrigin())

	require.ErrorIs(t, err, errStart)
	require.Empty(t, id)
	require.Empty(t, ledger.Take("demo"))
}

func TestLedger_End(t *testing.T) {
	tests := []struct {
		name       string
		endOwner   domain.ExtensionID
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

func TestLedger_SettlingReleasesTheOperation(t *testing.T) {
	tests := []struct {
		name   string
		settle func(ledger *operation.Ledger, ctx context.Context) error
	}{
		{name: "succeeded", settle: func(l *operation.Ledger, ctx context.Context) error { return l.Succeed(ctx, "op-1", "done") }},
		{name: "failed", settle: func(l *operation.Ledger, ctx context.Context) error { return l.Fail(ctx, "op-1", "broke") }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			done := &finisher{}
			ledger := operation.NewLedger(starter{next: "op-1"}, done)
			start(t, ledger, "demo")

			require.NoError(t, tc.settle(ledger, t.Context()))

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
