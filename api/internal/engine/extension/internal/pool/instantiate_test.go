package pool_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"
)

var errOpen = errors.New("open failed")

func TestCallReportsOpenFailures(t *testing.T) {
	tests := []struct {
		name  string
		err   error
		check func(
			t *testing.T,
			err error,
		)
	}{
		{
			name: "other",
			err:  errOpen,
			check: func(
				t *testing.T,
				err error,
			) {
				t.Helper()
				require.ErrorIs(t, err, errOpen)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig()
			r.opener.err = tt.err

			_, err := r.pool.Call(context.Background(), pool.User, actionExport)

			tt.check(t, err)
		})
	}
}

func TestFailedOpenFreesTheLaneForTheNextCall(t *testing.T) {
	r := newRig()
	r.opener.err = errOpen
	_, err := r.pool.Call(context.Background(), pool.User, actionExport)
	require.Error(t, err)
	r.opener.err = nil

	rec, done := r.hold(pool.User)

	require.Equal(t, 1, rec.instance)
	finish(t, rec, done)
}
