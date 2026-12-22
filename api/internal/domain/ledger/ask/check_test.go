package ask_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/ask"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func TestCheck(t *testing.T) {
	cases := []struct {
		name string
		kind row.Kind
		body any
		ok   bool
	}{
		{"an ask", row.KindAsk, ask.Ask{AskID: "a1", Event: "question"}, true},
		{"an ask without its id", row.KindAsk, ask.Ask{Event: "question"}, false},
		{"an ask without its event", row.KindAsk, ask.Ask{AskID: "a1"}, false},
		{"an answered ask", row.KindAskResolved, ask.Resolved{AskID: "a1", Resolution: ask.ResolutionAnswered}, true},
		{"a proceeded ask", row.KindAskResolved, ask.Resolved{AskID: "a1", Resolution: ask.ResolutionProceeded}, true},
		{"an abandoned ask", row.KindAskResolved, ask.Resolved{AskID: "a1", Resolution: ask.ResolutionAbandoned}, true},
		{"a resolution that is unknown", row.KindAskResolved, ask.Resolved{AskID: "a1", Resolution: "ignored"}, false},
		{"a resolution without its ask", row.KindAskResolved, ask.Resolved{Resolution: ask.ResolutionRefused}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry, err := row.NewRow(tc.kind, "T1", "", tc.body)
			require.NoError(t, err)
			assert.Equal(t, tc.ok, ask.Check(entry) == nil)
		})
	}
}
