package intent_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/intent"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/spy"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const loadIntentID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d202"

func TestLoadIntent(t *testing.T) {
	t.Parallel()

	tests := []loadIntentCase{
		{name: "returns what was stored", store: true},
		{name: "returns the zero intent when none was stored"},
		{name: "unknown operation", missing: true, wantCode: problem.NotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type loadIntentCase struct {
	name     string
	store    bool
	missing  bool
	wantCode problem.Code
}

func (c loadIntentCase) check(t *testing.T) {
	t.Parallel()

	ops, _ := spy.NewOps(t)
	clock := spy.NewClock()
	spy.MustStart(t, ops, clock, spy.TestSpec(loadIntentID))
	var want fact.Intent
	if c.store {
		want = spy.ConfirmedDelete()
		require.NoError(t, intent.StoreIntent(context.Background(), ops, clock, loadIntentID, want))
	}
	id := loadIntentID
	if c.missing {
		id = spy.OtherID
	}

	got, err := intent.LoadIntent(context.Background(), ops, id)

	assert.Equal(t, c.wantCode, spy.CodeOf(err))
	assert.Equal(t, want, got)
}
