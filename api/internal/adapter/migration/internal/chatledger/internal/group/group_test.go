package group_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/group"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/turn"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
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
		kind ledger.Kind
		body any
	}{
		"notice": {
			&group.Group{Notice: &turn.Turn{Text: "boom"}},
			ledger.KindTurnFailed,
			ledger.TurnFailed{Reason: group.ReasonNotice, Detail: "boom"},
		},
		"inferred": {
			&group.Group{RunnerID: "r", Inferred: &turn.Interruption{}},
			ledger.KindTurnEnded,
			ledger.TurnEnded{Status: string(ledger.TurnStatusInterrupted), Reason: group.KindInferred, RunnerID: "r"},
		},
		"daemon restart": {
			&group.Group{RunnerID: "r", Replies: []turn.Turn{reply("running", false)}},
			ledger.KindTurnEnded,
			ledger.TurnEnded{Status: string(ledger.TurnStatusInterrupted), Reason: ledger.ReasonDaemonRestart, RunnerID: "r"},
		},
		"failed": {
			&group.Group{Replies: []turn.Turn{reply(group.StatusFailed, false)}},
			ledger.KindTurnFailed,
			ledger.TurnFailed{Reason: group.StatusFailed},
		},
		"abandoned": {
			&group.Group{RunnerID: "r", Replies: []turn.Turn{reply(group.StatusAbandoned, false)}},
			ledger.KindTurnEnded,
			ledger.TurnEnded{Status: string(ledger.TurnStatusInterrupted), Reason: group.StatusAbandoned, RunnerID: "r"},
		},
		"done": {
			&group.Group{RunnerID: "r", Replies: []turn.Turn{reply("done", true)}},
			ledger.KindTurnEnded,
			ledger.TurnEnded{Status: string(ledger.TurnStatusDone), RunnerID: "r", Effort: "high", Diff: "d"},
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
