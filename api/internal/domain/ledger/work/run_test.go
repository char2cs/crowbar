package work_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/work"
)

type told struct {
	kind row.Kind
	body map[string]any
}

func did(
	toolID string,
	phase string,
	more ...map[string]any,
) told {
	body := map[string]any{"toolId": toolID, "phase": phase}
	for _, extra := range more {
		for key, value := range extra {
			body[key] = value
		}
	}
	return told{row.KindToolCall, body}
}

func said() told { return told{row.KindAssistantText, map[string]any{"messageId": "m"}} }

func started() told { return told{row.KindTurnStarted, map[string]any{}} }

func at(
	seq int,
) time.Time {
	return time.Unix(int64(seq), 0).UTC()
}

func rowsOf(
	t *testing.T,
	all []told,
) (
	rows []row.Row,
) {
	t.Helper()
	for i, one := range all {
		body, err := json.Marshal(one.body)
		require.NoError(t, err)
		rows = append(rows, row.Row{Seq: int64(i + 1), Kind: one.kind, TurnID: "T1", At: at(i + 1), Body: body})
	}
	return rows
}

func TestRun_CountsTheStepsThatStandBeforeAPage(t *testing.T) {
	failed, asked := did("b", "fail"), told{row.KindAsk, map[string]any{"askId": "q"}}
	askedFor := told{row.KindAsk, map[string]any{"askId": "q", "toolId": "b"}}
	helper, own := map[string]any{"kind": "subagent"}, map[string]any{"name": "mcp__crw__rename"}
	page := []told{did("z", "pre"), did("z", "post")}
	cases := []struct {
		name   string
		before []told
		page   []told
		steps  int64
		since  int
	}{
		{"each call once", []told{started(), did("a", "pre"), did("a", "post"), did("b", "post")}, page, 2, 2},
		{"up to what was said between", []told{did("a", "post"), said(), did("b", "post")}, page, 1, 3},
		{"up to a call that failed", []told{did("a", "post"), did("b", "pre"), failed, did("c", "post")}, page, 1, 4},
		{"up to a question", []told{did("a", "post"), asked, did("b", "post")}, page, 1, 3},
		{"up to a call that was asked about", []told{did("a", "post"), did("b", "pre"), askedFor, did("b", "post"), did("c", "post")}, page, 1, 5},
		{"up to a helper that was started", []told{did("a", "post"), did("b", "pre", helper), did("b", "post"), did("c", "post")}, page, 1, 4},
		{"not its own bookkeeping", []told{did("a", "post"), did("b", "pre", own), did("b", "post")}, page, 1, 1},
		{"not a call the page shows", []told{did("a", "post"), did("z", "pre")}, []told{did("z", "post")}, 1, 1},
		{"the thoughts of a turn that only worked", []told{started(), {row.KindReasoning, map[string]any{"messageId": "r"}}, did("a", "post")}, page, 2, 2},
		{"none when the page starts with words", []told{did("a", "post")}, []told{said(), did("z", "post")}, 0, 0},
		{"none when the page starts with a failed call", []told{did("a", "post")}, []told{did("z", "pre"), did("z", "fail")}, 0, 0},
		{"none when the page starts the turn", nil, page, 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rows := rowsOf(t, append(append([]told{}, tc.before...), tc.page...))
			run := work.RunBefore(rows[len(tc.before):])
			for i := len(tc.before) - 1; i >= 0; i-- {
				run.Follow(rows[i])
			}
			if tc.steps == 0 {
				assert.Nil(t, run.Earlier())
				return
			}
			assert.Equal(t, &work.Earlier{Steps: tc.steps, Since: at(tc.since)}, run.Earlier())
		})
	}
}

func TestRun_IsClosedOnceItsBeginningWasSeen(t *testing.T) {
	rows := rowsOf(t, []told{started(), did("a", "post"), did("b", "post")})
	run := work.RunBefore(rows[2:])
	run.Follow(rows[1])
	assert.True(t, run.Open())
	run.Follow(rows[0])
	assert.False(t, run.Open())
}
