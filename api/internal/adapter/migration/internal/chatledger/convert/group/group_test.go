package group_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/convert/group"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat/turn"
	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	ledgerturn "github.com/char2cs/crowbar/api/internal/domain/ledger/turn"
)

func reply(
	status string,
) (
	running turn.Turn,
) {
	return turn.Turn{Status: status, Effort: "high", Diff: "d"}
}

func ended(
	status string,
) (
	done turn.Turn,
) {
	done = reply(status)
	now := time.Now()
	done.EndedAt = &now
	return done
}

func TestGroup_NeedsEnd(t *testing.T) {
	var nilGroup *group.Group
	cases := map[string]struct {
		g    *group.Group
		want bool
	}{
		"nil":                 {nilGroup, false},
		"no replies":          {&group.Group{}, true},
		"open reply":          {&group.Group{Replies: []turn.Turn{reply("running")}}, true},
		"ended reply":         {&group.Group{Replies: []turn.Turn{ended("done")}}, false},
		"failed status":       {&group.Group{Replies: []turn.Turn{reply(group.StatusFailed)}}, false},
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
			&group.Group{RunnerID: "r", Replies: []turn.Turn{reply("running")}},
			ledgerrow.KindTurnEnded,
			ledgerturn.Ended{Status: string(ledgerturn.StatusInterrupted), Reason: ledgerprompt.ReasonDaemonRestart, RunnerID: "r"},
		},
		"failed": {
			&group.Group{Replies: []turn.Turn{reply(group.StatusFailed)}},
			ledgerrow.KindTurnFailed,
			ledgerturn.Failed{Reason: group.StatusFailed},
		},
		"abandoned": {
			&group.Group{RunnerID: "r", Replies: []turn.Turn{reply(group.StatusAbandoned)}},
			ledgerrow.KindTurnEnded,
			ledgerturn.Ended{Status: string(ledgerturn.StatusInterrupted), Reason: group.StatusAbandoned, RunnerID: "r"},
		},
		"done": {
			&group.Group{RunnerID: "r", Replies: []turn.Turn{ended("done")}},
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
