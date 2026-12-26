package supplier_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainop "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/supplier"
	portoperation "github.com/char2cs/crowbar/api/internal/engine/extension/port/operation"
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
	_ event.Origin,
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
	err     error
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
	return f.err
}

func start(
	t *testing.T,
	ledger supplier.Ledger,
) string {
	t.Helper()
	id, err := ledger.Start(t.Context(), "demo", "space", "demo.job", "job", "", "", event.UserOrigin())
	require.NoError(t, err)
	return id
}

func TestLedger_Start(t *testing.T) {
	ledger := supplier.NewLedger(starter{err: errStart}, &finisher{}, &lapser{})

	id, err := ledger.Start(t.Context(), "demo", "space", "demo.job", "job", "", "", event.UserOrigin())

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
			ledger := supplier.NewLedger(starter{next: "op-1"}, done, &lapser{})
			start(t, ledger)

			require.NoError(t, ledger.End(t.Context(), tc.endOwner, "Demo"))

			require.Equal(t, tc.wantFailed, done.failed)
		})
	}
}

func succeed(
	ctx context.Context,
	ledger supplier.Ledger,
) error {
	return ledger.Succeed(ctx, "op-1", "done")
}

func fail(
	ctx context.Context,
	ledger supplier.Ledger,
) error {
	return ledger.Fail(ctx, "op-1", "broke")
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
			ledger := supplier.NewLedger(starter{next: "op-1"}, done, &lapser{})
			start(t, ledger)

			require.NoError(t, tc.settle(t.Context(), ledger))

			require.Empty(t, ledger.Take("demo"))
		})
	}
}

func TestLedger_TakeEmptiesTheOwner(t *testing.T) {
	ledger := supplier.NewLedger(starter{next: "op-1"}, &finisher{}, &lapser{})
	start(t, ledger)

	first := ledger.Take("demo")
	second := ledger.Take("demo")

	require.True(t, slices.Equal([]string{"op-1"}, first))
	require.Empty(t, second)
}

type lapser struct {
	portoperation.Lease
	err error
}

func (l *lapser) Lapse(
	context.Context,
	string,
	problem.Problem,
) error {
	return l.err
}

func TestLedger_Lapse(t *testing.T) {
	tests := []struct {
		name  string
		err   error
		ended bool
	}{
		{name: "a lapsed operation is no longer open"},
		{name: "a closed operation is no longer open", err: problem.New(problem.Conflict, "closed")},
		{name: "a lapse that failed leaves it open", err: errStart, ended: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			done := &finisher{}
			ledger := supplier.NewLedger(starter{next: "op-1"}, done, &lapser{err: tt.err})
			id := start(t, ledger)

			err := ledger.Lapse(t.Context(), id, problem.Problem{Code: problem.Timeout, Message: "timed out"})

			require.ErrorIs(t, err, tt.err)
			require.NoError(t, ledger.End(t.Context(), "demo", "Demo"))
			require.Equal(t, tt.ended, done.failed[id] != "")
		})
	}
}

func TestLedger_EndTreatsAnEndedOperationAsSettled(t *testing.T) {
	tests := []struct {
		name    string
		failure error
		want    error
	}{
		{name: "already ended", failure: fmt.Errorf("stale: %w", problem.ErrConflict)},
		{name: "another failure is reported", failure: errStart, want: errStart},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ledger := supplier.NewLedger(starter{next: "op-1"}, &finisher{err: tt.failure}, &lapser{})
			start(t, ledger)

			require.ErrorIs(t, ledger.End(t.Context(), "demo", "Demo"), tt.want)
		})
	}
}
