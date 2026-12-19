package retry_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	finishpkg "github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/finish"
	lapsepkg "github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/retry"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const attemptID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d207"

func TestBeginAttempt(t *testing.T) {
	t.Parallel()

	tests := []attemptCase{
		{name: "a running attempt is returned again", begins: 2, wantKey: attemptID + "/attempt-1", wantVersion: 1},
		{name: "a lapsed operation starts the next attempt", lapse: true, begins: 1, wantKey: attemptID + "/attempt-2", wantVersion: 3},
		{name: "a second call during the retry returns it", lapse: true, begins: 2, wantKey: attemptID + "/attempt-2", wantVersion: 3},
		{name: "a failed operation starts the next attempt", fail: true, begins: 1, wantKey: attemptID + "/attempt-2", wantVersion: 3},
		{name: "a finished operation is refused", finish: true, begins: 1, wantCode: problem.Conflict},
		{name: "unknown operation", missing: true, begins: 1, wantCode: problem.NotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type attemptCase struct {
	name        string
	lapse       bool
	fail        bool
	finish      bool
	missing     bool
	begins      int
	wantKey     string
	wantVersion int
	wantCode    problem.Code
}

func (c attemptCase) check(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	ops, _ := spy.NewOps(t)
	clock := spy.NewClock()
	spy.MustStart(t, ops, clock, spy.TestSpec(attemptID))
	c.end(t, ops, clock)
	id := attemptID
	if c.missing {
		id = spy.OtherID
	}

	var key string
	var err error
	for range c.begins {
		var begun idempotency.Key
		begun, err = retry.BeginAttempt(ctx, ops, clock, id)
		key = begun.String()
	}

	assert.Equal(t, c.wantCode, spy.CodeOf(err))
	assert.Equal(t, c.wantKey, key)
	if err == nil {
		got := spy.MustFind(t, ops, id)
		assert.Equal(t, domainoperation.Running, got.State)
		assert.Equal(t, c.wantVersion, got.Version)
	}
}

func (c attemptCase) end(
	t *testing.T,
	ops store.Operations,
	clock fact.Clock,
) {
	t.Helper()
	ctx := context.Background()
	switch {
	case c.lapse:
		_, err := lapsepkg.Lapse(ctx, ops, clock, attemptID, "Crowbar restarted")
		require.NoError(t, err)
	case c.fail:
		_, err := finishpkg.Fail(ctx, ops, clock, attemptID, problem.New(problem.Conflict, "boom"))
		require.NoError(t, err)
	case c.finish:
		_, err := finishpkg.Finish(ctx, ops, clock, attemptID)
		require.NoError(t, err)
	}
}
