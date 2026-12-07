package wacogo

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

var errGuarded = errors.New("guarded")

func panicWithError() error {
	values := make([]bool, 0)
	position := len(values) + 1
	_ = values[position]
	return nil
}

func panicWithValue() error {
	var values []int
	return fmt.Errorf("unreachable %d", values[1])
}

func assertCrash(
	t *testing.T,
	err error,
) {
	t.Helper()
	var crash *InstanceCrashError
	require.ErrorAs(t, err, &crash)
}

func assertNoCrash(
	t *testing.T,
	err error,
) {
	t.Helper()
	var crash *InstanceCrashError
	require.NotErrorAs(t, err, &crash)
}

func verifyGuard(
	t *testing.T,
	run func() error,
	assertKind func(*testing.T, error),
	wantText string,
) {
	t.Helper()
	err := guard("action", run)
	assertKind(t, err)
	if wantText == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorContains(t, err, wantText)
}

func TestGuard(t *testing.T) {
	tests := []struct {
		name       string
		run        func() error
		assertKind func(*testing.T, error)
		wantText   string
	}{
		{name: "success", run: func() error { return nil }, assertKind: assertNoCrash},
		{name: "plain error passes through", run: func() error { return errGuarded }, assertKind: assertNoCrash, wantText: "guarded"},
		{name: "runtime panic", run: panicWithError, assertKind: assertCrash, wantText: "out of range"},
		{name: "index panic", run: panicWithValue, assertKind: assertCrash, wantText: "out of range"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { verifyGuard(t, tt.run, tt.assertKind, tt.wantText) })
	}
}

func TestClassify(t *testing.T) {
	tests := []struct {
		name      string
		err       error
		wantNil   bool
		wantCrash bool
	}{
		{name: "nil", wantNil: true},
		{name: "guest failure is a crash", err: errGuarded, wantCrash: true},
		{name: "argument error is not a crash", err: fmt.Errorf("x: %w", ErrArgument)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := classify("action", tt.err)
			var crash *InstanceCrashError
			require.Equal(t, tt.wantCrash, errors.As(err, &crash))
			require.Equal(t, tt.wantNil, err == nil)
		})
	}
}
