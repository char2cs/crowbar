package intent_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/intent"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const storeIntentID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d201"

func TestStoreIntent(t *testing.T) {
	t.Parallel()

	tests := []storeIntentCase{
		{name: "stores the intent on a running operation"},
		{name: "stores an intent with no action", intent: fact.Intent{Origin: origin.UserOrigin()}, noAction: true},
		{name: "unknown operation", missing: true, wantCode: problem.NotFound},
		{name: "refused once cancelled", cancelled: true, wantCode: problem.Conflict},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type storeIntentCase struct {
	name      string
	intent    fact.Intent
	noAction  bool
	missing   bool
	cancelled bool
	wantCode  problem.Code
}

func (c storeIntentCase) check(t *testing.T) {
	t.Parallel()

	ops, _ := NewOps(t)
	clock := NewClock()
	MustStart(t, ops, clock, SpecOf(storeIntentID))
	if c.cancelled {
		_, err := dismiss.Cancel(context.Background(), ops, clock, storeIntentID)
		require.NoError(t, err)
	}
	given := c.intent
	if !c.noAction {
		given = ConfirmedDelete()
	}
	id := storeIntentID
	if c.missing {
		id = OtherID
	}

	err := intent.StoreIntent(context.Background(), ops, clock, id, given)

	assert.Equal(t, c.wantCode, CodeOf(err))
	if err != nil {
		return
	}
	stored := MustFind(t, ops, id)
	assert.Equal(t, given.Origin, stored.Origin)
	assert.Equal(t, given.Action, stored.Action)
	assert.Equal(t, given.Consent, stored.Consent)
	assert.Equal(t, given.ResumeConsent, stored.ResumeConsent)
	assert.Equal(t, 2, stored.Version)
}
