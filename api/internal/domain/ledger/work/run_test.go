package work_test

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/work"
)

const (
	ownTurn = "T1"
	noTurn  = "none"
)

type told struct {
	kind row.Kind
	body map[string]any
	turn string
}

func (one told) in(
	turn string,
) told {
	one.turn = turn
	return one
}

func prompted(
	requestID string,
) told {
	return told{kind: row.KindUserMessage, body: map[string]any{"requestId": requestID}}.in("T2")
}

func takenIn() told {
	return told{kind: row.KindPromptSettled, body: map[string]any{"requestId": "r", "consumed": true}}.in(noTurn)
}

func turnedDown(
	reason string,
) told {
	return told{kind: row.KindPromptSettled, body: map[string]any{"requestId": "r", "reason": reason}}.in(noTurn)
}

func marked(
	kind string,
) told {
	return told{kind: row.KindMarker, body: map[string]any{"kind": kind}}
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
	return told{kind: row.KindToolCall, body: body}
}

func said() told { return told{kind: row.KindAssistantText, body: map[string]any{"messageId": "m"}} }

func started() told { return told{kind: row.KindTurnStarted, body: map[string]any{}} }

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
		turn := strings.TrimPrefix(cmp.Or(one.turn, ownTurn), noTurn)
		rows = append(rows, row.Row{Seq: int64(i + 1), Kind: one.kind, TurnID: turn, At: at(i + 1), Body: body})
	}
	return rows
}

func followed(
	t *testing.T,
	before []told,
	page []told,
) (
	run *work.Run,
) {
	t.Helper()
	rows := rowsOf(t, slices.Concat(before, page))
	run = work.RunBefore(rows[len(before):])
	for _, r := range slices.Backward(rows[:len(before)]) {
		run.Follow(r)
	}
	return run
}

func earlierOf(
	steps int64,
	since int,
) *work.Earlier {
	if steps == 0 {
		return nil
	}
	return &work.Earlier{Steps: steps, Since: at(since)}
}

func TestRun_CountsTheStepsThatStandBeforeAPage(t *testing.T) {
	failed, asked := did("b", "fail"), told{kind: row.KindAsk, body: map[string]any{"askId": "q"}}
	askedFor := told{kind: row.KindAsk, body: map[string]any{"askId": "q", "toolId": "b"}}
	helper, own := map[string]any{"kind": "subagent"}, map[string]any{"name": "mcp__crw__rename"}
	thought := told{kind: row.KindReasoning, body: map[string]any{"messageId": "r"}}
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
		{"the thoughts of a turn that only worked", []told{started(), thought, did("a", "post")}, page, 2, 2},
		{"none when the page starts with words", []told{did("a", "post")}, []told{said(), did("z", "post")}, 0, 0},
		{"none when the page starts with a failed call", []told{did("a", "post")}, []told{did("z", "pre"), did("z", "fail")}, 0, 0},
		{"past a prompt that still waits", []told{started(), did("a", "post"), prompted("r"), did("b", "post")}, page, 2, 2},
		{"up to where a waiting prompt was taken in", []told{started(), did("a", "post"), prompted("r"), did("b", "post"), takenIn(), did("c", "post")}, page, 1, 6},
		{"up to where a prompt was refused", []told{started(), did("a", "post"), prompted("r"), turnedDown("refused"), did("c", "post")}, page, 1, 5},
		{"past a prompt that was taken back", []told{started(), did("a", "post"), prompted("r"), turnedDown("retracted"), did("c", "post")}, page, 2, 2},
		{"not a call that began before the prompt was taken in", []told{started(), did("a", "pre"), prompted("r"), takenIn(), did("a", "post"), did("c", "post")}, page, 1, 6},
		{"the thoughts only without a prompt between", []told{started(), thought, did("a", "post"), prompted("r"), takenIn(), did("c", "post")}, page, 1, 6},
		{"the thoughts when the prompt was taken in at the start", []told{prompted("r"), started(), takenIn(), thought, did("a", "post")}, page, 2, 4},
		{"up to a prompt typed elsewhere", []told{did("a", "post"), prompted(""), did("b", "post")}, page, 1, 3},
		{"up to a drawn line of no turn", []told{did("a", "post"), marked("model_changed").in(noTurn), did("b", "post")}, page, 1, 3},
		{"past a line that is not drawn", []told{did("a", "post"), marked("compaction_started").in(noTurn), did("b", "post")}, page, 2, 1},
		{"past a line of the turn itself", []told{did("a", "post"), marked("compaction_ended"), did("b", "post")}, page, 2, 1},
		{"past a prompt that waits on the page", []told{did("a", "post")}, []told{prompted("r"), did("z", "post")}, 1, 1},
		{"none when a prompt was taken in first on the page", []told{did("a", "post")}, []told{takenIn(), did("z", "post")}, 0, 0},
		{"none when the page starts with its turn", []told{did("a", "post")}, []told{started(), did("z", "post")}, 0, 0},
		{"none when the page starts the turn", nil, page, 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, earlierOf(tc.steps, tc.since), followed(t, tc.before, tc.page).Earlier())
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
