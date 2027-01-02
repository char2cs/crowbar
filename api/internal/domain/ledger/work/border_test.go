package work

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func TestParts_KnowsTheRowsThatStandBetweenTwoCallsOfATurn(t *testing.T) {
	cases := map[string]struct {
		row  row.Row
		body string
		want bool
	}{
		"a prompt that waits":            {row.Row{Kind: row.KindUserMessage, TurnID: "T2"}, `{"requestId":"r"}`, false},
		"a prompt typed elsewhere":       {row.Row{Kind: row.KindUserMessage, TurnID: "T2"}, `{}`, true},
		"a prompt that began its turn":   {row.Row{Kind: row.KindTurnStarted, TurnID: "T2"}, `{"requestId":"r"}`, true},
		"a turn without a prompt":        {row.Row{Kind: row.KindTurnStarted, TurnID: "T2"}, `{}`, false},
		"a prompt taken in":              {row.Row{Kind: row.KindPromptSettled}, `{"requestId":"r","consumed":true}`, true},
		"a prompt refused":               {row.Row{Kind: row.KindPromptSettled}, `{"requestId":"r","reason":"not_started"}`, true},
		"a prompt taken back":            {row.Row{Kind: row.KindPromptSettled}, `{"requestId":"r","reason":"retracted"}`, false},
		"a new model":                    {row.Row{Kind: row.KindMarker}, `{"kind":"model_changed"}`, true},
		"a line of the turn itself":      {row.Row{Kind: row.KindMarker, TurnID: "T1"}, `{"kind":"compaction_ended"}`, false},
		"a note the page does not draw":  {row.Row{Kind: row.KindMarker}, `{"kind":"notification"}`, false},
		"a line in the work of a helper": {row.Row{Kind: row.KindMarker, Scope: "s"}, `{"kind":"warning"}`, false},
		"a body that can not be read":    {row.Row{Kind: row.KindUserMessage}, `[`, false},
		"a call":                         {row.Row{Kind: row.KindToolCall}, `{}`, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			tc.row.Body = json.RawMessage(tc.body)
			assert.Equal(t, tc.want, parts(tc.row))
		})
	}
}
