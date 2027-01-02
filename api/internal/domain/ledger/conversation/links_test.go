package conversation_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/conversation"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func TestLinks_ARowWantsWhatItContinuesAndNothingOnceItOpensIt(t *testing.T) {
	cases := []struct {
		name string
		kind row.Kind
		body string
		want bool
	}{
		{"a call that ended wants its beginning", row.KindToolCall, `{"toolId":"a","phase":"post"}`, false},
		{"a call that began wants nothing", row.KindToolCall, `{"toolId":"a","phase":"pre"}`, true},
		{"a restated plan wants nothing", row.KindPlan, `{"op":"replace"}`, true},
		{"a changed step wants its plan", row.KindPlan, `{"op":"upsert"}`, false},
		{"a body nobody can read wants nothing", row.KindToolCall, `{`, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			trail := conversation.NewTrail(nil, nil)

			trail.Follow(row.Row{Kind: tc.kind, Body: json.RawMessage(tc.body)})

			assert.Equal(t, tc.want, trail.Complete())
		})
	}
}
