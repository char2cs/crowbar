package group_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/group"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/turn"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func reply(
	status string,
	ended bool,
) turn.Turn {
	t := turn.Turn{Status: status, Effort: "high", Diff: "d"}
	if ended {
		now := time.Now()
		t.EndedAt = &now
	}
	return t
}

func TestGroup_NeedsEnd(t *testing.T) {
	var nilGroup *group.Group
	cases := map[string]struct {
		g    *group.Group
		want bool
	}{
		"nil":                 {nilGroup, false},
		"no replies":          {&group.Group{}, true},
		"open reply":          {&group.Group{Replies: []turn.Turn{reply("running", false)}}, true},
		"ended reply":         {&group.Group{Replies: []turn.Turn{reply("done", true)}}, false},
		"failed status":       {&group.Group{Replies: []turn.Turn{reply(group.StatusFailed, false)}}, false},
		"notice":              {&group.Group{Notice: &turn.Turn{}}, false},
		"inferred interrupts": {&group.Group{Inferred: &turn.Interruption{}}, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.g.NeedsEnd())
		})
	}
}

func TestGroup_Ending(t *testing.T) {
	cases := map[string]struct {
		g    *group.Group
		kind ledgerrow.Kind
		body any
	}{
		"notice": {
			&group.Group{Notice: &turn.Turn{Text: "boom"}},
			ledgerrow.KindTurnFailed,
			ledgerturn.Failed{Reason: group.ReasonNotice, Detail: "boom"},
		},
		"inferred": {
			&group.Group{RunnerID: "r", Inferred: &turn.Interruption{}},
			ledgerrow.KindTurnEnded,
			ledgerturn.Ended{Status: string(ledgerturn.StatusInterrupted), Reason: group.KindInferred, RunnerID: "r"},
		},
		"daemon restart": {
			&group.Group{RunnerID: "r", Replies: []turn.Turn{reply("running", false)}},
			ledgerrow.KindTurnEnded,
			ledgerturn.Ended{Status: string(ledgerturn.StatusInterrupted), Reason: ledgerprompt.ReasonDaemonRestart, RunnerID: "r"},
		},
		"failed": {
			&group.Group{Replies: []turn.Turn{reply(group.StatusFailed, false)}},
			ledgerrow.KindTurnFailed,
			ledgerturn.Failed{Reason: group.StatusFailed},
		},
		"abandoned": {
			&group.Group{RunnerID: "r", Replies: []turn.Turn{reply(group.StatusAbandoned, false)}},
			ledgerrow.KindTurnEnded,
			ledgerturn.Ended{Status: string(ledgerturn.StatusInterrupted), Reason: group.StatusAbandoned, RunnerID: "r"},
		},
		"done": {
			&group.Group{RunnerID: "r", Replies: []turn.Turn{reply("done", true)}},
			ledgerrow.KindTurnEnded,
			ledgerturn.Ended{Status: string(ledgerturn.StatusDone), RunnerID: "r", Effort: "high", Diff: "d"},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			kind, body := tc.g.Ending()
			assert.Equal(t, tc.kind, kind)
			assert.Equal(t, tc.body, body)
		})
	}
}
