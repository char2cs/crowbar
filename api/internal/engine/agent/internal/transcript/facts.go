package transcript

import (
	"cmp"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var errNoTurn = fmt.Errorf("transcript: a message of no turn: %w", port.ErrHookNotRecorded)

func mapText(
	st ledger.State,
	ev canonical.Event,
	src RowSource,
) (
	[]ledger.Row,
	RowEffects,
	error,
) {
	scope := subagentScope(ev)
	if ev.Kind == hook.MessageComplete {
		rows, err := mapComplete(st, ev, src, scope)
		return rows, RowEffects{}, err
	}
	delta := ev.Delta
	if delta == nil {
		return nil, RowEffects{}, nil
	}
	if ev.Kind == hook.MessageDelta && delta.Sequenced {
		return mapChunk(st, ev, src, scope)
	}
	return mapDraft(st, ev, src, scope)
}

func mapDraft(
	st ledger.State,
	ev canonical.Event,
	src RowSource,
	scope string,
) (
	[]ledger.Row,
	RowEffects,
	error,
) {
	d := ev.Delta
	turnID, _ := turnFor(st, src, scope, d.TurnID)
	draft := RowDraftDelta{TurnID: turnID, Scope: scope, ID: d.MessageID, Index: d.Index, Text: d.Text}
	switch ev.Kind {
	case hook.ReasoningDelta:
		draft.Kind = KindReasoning
	case hook.ToolOutputDelta:
		draft.Kind = KindToolOutput
	case hook.DiffUpdate:
		draft.Kind, draft.Replace = KindDiff, true
	}
	if draft.Kind != KindAnswer {
		draft.ID = cmp.Or(d.MessageID, d.TurnID)
	}
	unnamed := draft.ID == "" && draft.Kind == KindAnswer
	empty := d.Text == "" && !draft.Replace
	if unnamed || empty {
		return nil, RowEffects{}, nil
	}
	return nil, RowEffects{Live: &draft}, nil
}

func mapChunk(
	st ledger.State,
	ev canonical.Event,
	src RowSource,
	scope string,
) (
	[]ledger.Row,
	RowEffects,
	error,
) {
	d := ev.Delta
	if d.MessageID == "" || st.HasChunk(scope, d.MessageID, d.Index) {
		return nil, RowEffects{}, nil
	}
	turnID, reply, err := chunkTurn(st, src, scope, d)
	if err != nil {
		return nil, RowEffects{}, err
	}
	row, err := ledger.NewRow(ledger.KindAssistantText, turnID, scope, ledger.AssistantText{
		MessageID: d.MessageID, Index: d.Index, Final: d.Final, Text: d.Text, Reply: reply,
	})
	if err != nil {
		return nil, RowEffects{}, err
	}
	live := &RowDraftDelta{
		TurnID: turnID, Scope: scope, ID: d.MessageID, Kind: KindAnswer,
		Index: d.Index, Numbered: true, Text: d.Text,
	}
	return []ledger.Row{row}, RowEffects{Live: live}, nil
}

func chunkTurn(
	st ledger.State,
	src RowSource,
	scope string,
	d *canonical.MessageDelta,
) (
	turnID string,
	reply string,
	err error,
) {
	turnID, known := st.MessageTurn(scope, d.MessageID)
	if known {
		return turnID, "", nil
	}
	turnID, ok := turnFor(st, src, scope, d.TurnID)
	if !ok {
		return "", "", errNoTurn
	}
	turnID = endedReplyOf(st, scope, turnID, d)
	return turnID, joinedReply(st, scope, turnID, d), nil
}

func endedReplyOf(
	st ledger.State,
	scope string,
	turnID string,
	d *canonical.MessageDelta,
) string {
	if scope != "" || d.Index != 0 {
		return turnID
	}
	if prev, reply, ok := st.ReplyBefore(turnID); ok && ledger.Related(d.Text, reply) {
		return prev
	}
	return turnID
}

func joinedReply(
	st ledger.State,
	scope string,
	turnID string,
	d *canonical.MessageDelta,
) string {
	id, text, has := st.Reply(turnID)
	continues := d.Index != 0 || ledger.Related(d.Text, text)
	own := has && scope == ""
	if own && continues {
		return id
	}
	return ""
}

func mapComplete(
	st ledger.State,
	ev canonical.Event,
	src RowSource,
	scope string,
) (
	[]ledger.Row,
	error,
) {
	c := ev.Complete
	if c == nil || c.MessageID == "" {
		return nil, nil
	}
	if c.Text == "" {
		return nil, nil
	}
	if st.HasChunk(scope, c.MessageID, ledger.IndexComplete) {
		return nil, nil
	}
	turnID, ok := st.MessageTurn(scope, c.MessageID)
	if !ok {
		turnID, ok = turnFor(st, src, scope, c.TurnID)
	}
	if !ok {
		return nil, errNoTurn
	}
	row, err := ledger.NewRow(ledger.KindAssistantText, turnID, scope, ledger.AssistantText{
		MessageID: c.MessageID, Index: ledger.IndexComplete, Text: c.Text, Phase: c.Phase,
	})
	return []ledger.Row{row}, err
}
