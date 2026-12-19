package command

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const storeIntentID = "0b8f3a52-1f0e-4a8e-9a53-3a52f4c4d201"

func confirmedDelete() Intent {
	return Intent{
		Origin: origin.User(),
		Action: &domainoperation.Action{
			ID:     "git.remove-done",
			Target: testFolder,
			Values: []byte(`{"force":true}`),
		},
		Consent:       consent.DiscardWorkAtRisk,
		ResumeConsent: consent.KeepWorkAtRisk,
	}
}

func TestStoreIntent(t *testing.T) {
	t.Parallel()

	tests := []storeIntentCase{
		{name: "stores the intent on a running operation"},
		{name: "stores an intent with no action", intent: Intent{Origin: origin.User()}, noAction: true},
		{name: "unknown operation", missing: true, wantCode: problem.NotFound},
		{name: "refused once cancelled", cancelled: true, wantCode: problem.Conflict},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type storeIntentCase struct {
	name      string
	intent    Intent
	noAction  bool
	missing   bool
	cancelled bool
	wantCode  problem.Code
}

func (c storeIntentCase) check(t *testing.T) {
	t.Parallel()

	ops, _ := newOps(t)
	clock := newClock()
	mustStart(t, ops, clock, testSpec(storeIntentID))
	if c.cancelled {
		_, err := Cancel(context.Background(), ops, clock, storeIntentID)
		require.NoError(t, err)
	}
	intent := c.intent
	if !c.noAction {
		intent = confirmedDelete()
	}
	id := storeIntentID
	if c.missing {
		id = otherID
	}

	err := StoreIntent(context.Background(), ops, clock, id, intent)

	assert.Equal(t, c.wantCode, codeOf(err))
	if err != nil {
		return
	}
	stored := mustFind(t, ops, id)
	assert.Equal(t, intent.Origin, stored.Origin)
	assert.Equal(t, intent.Action, stored.Action)
	assert.Equal(t, intent.Consent, stored.Consent)
	assert.Equal(t, intent.ResumeConsent, stored.ResumeConsent)
	assert.Equal(t, 2, stored.Version)
}
