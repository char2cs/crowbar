package session_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/session"
)

func TestCheck(t *testing.T) {
	cases := []struct {
		name string
		kind row.Kind
		body any
		ok   bool
	}{
		{"an assigned binding", row.KindSessionBound, session.Bound{Provider: "p", SessionID: "s", Cause: session.CauseAssigned}, true},
		{"a cleared binding", row.KindSessionBound, session.Bound{Provider: "p", SessionID: "s", Cause: session.CauseCleared}, true},
		{"a moved binding from an owner", row.KindSessionBound, session.Bound{Provider: "p", SessionID: "s", Cause: session.CauseMoved, From: "c1"}, true},
		{"a moved binding without an owner", row.KindSessionBound, session.Bound{Provider: "p", SessionID: "s", Cause: session.CauseMoved}, false},
		{"a binding with an unknown cause", row.KindSessionBound, session.Bound{Provider: "p", SessionID: "s", Cause: "other"}, false},
		{"a binding without a session", row.KindSessionBound, session.Bound{Provider: "p", Cause: session.CauseFresh}, false},
		{"a lost session", row.KindSessionLost, session.Lost{Provider: "p", SessionID: "s"}, true},
		{"a lost session without its identity", row.KindSessionLost, session.Lost{Provider: "p"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry, err := row.NewRow(tc.kind, "", "", tc.body)
			require.NoError(t, err)
			assert.Equal(t, tc.ok, session.Check(entry) == nil)
		})
	}
}
