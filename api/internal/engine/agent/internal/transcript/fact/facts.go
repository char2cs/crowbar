package fact

import (
	"cmp"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/delta"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/turn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var errNoTurn = fmt.Errorf("transcript: a message of no turn: %w", port.ErrHookNotRecorded)

func MapText(
	st ledger.State,
	ev model.CanonicalEvent,
	src row.Source,
) (
	[]ledger.Row,
	row.Effects,
	error,
) {
	scope := turn.SubagentScope(ev)
	if ev.Kind == model.HookMessageComplete {
		rows, err := mapComplete(st, ev, src, scope)
		return rows, row.Effects{}, err
	}
	delta := ev.Delta
	if delta == nil {
		return nil, row.Effects{}, nil
	}
	if ev.Kind == model.HookMessageDelta && delta.Sequenced {
		return mapChunk(st, ev, src, scope)
	}
	return mapDraft(st, ev, src, scope)
}

func mapDraft(
	st ledger.State,
	ev model.CanonicalEvent,
	src row.Source,
	scope string,
) (
	[]ledger.Row,
	row.Effects,
	error,
) {
	d := ev.Delta
	turnID, _ := turn.For(st, src, scope, d.TurnID)
	draft := delta.RowDraftDelta{TurnID: turnID, Scope: scope, ID: d.MessageID, Index: d.Index, Text: d.Text}
	switch ev.Kind {
	case model.HookReasoningDelta:
		draft.Kind = delta.KindReasoning
	case model.HookToolOutputDelta:
		draft.Kind = delta.KindToolOutput
	case model.HookDiffUpdate:
		draft.Kind, draft.Replace = delta.KindDiff, true
	}
	if draft.Kind != delta.KindAnswer {
		draft.ID = cmp.Or(d.MessageID, d.TurnID)
	}
	unnamed := draft.ID == "" && draft.Kind == delta.KindAnswer
	empty := d.Text == "" && !draft.Replace
	if unnamed || empty {
		return nil, row.Effects{}, nil
	}
	return nil, row.Effects{Live: &draft}, nil
}

func mapChunk(
	st ledger.State,
	ev model.CanonicalEvent,
	src row.Source,
	scope string,
) (
	[]ledger.Row,
	row.Effects,
	error,
) {
	d := ev.Delta
	if d.MessageID == "" || st.HasChunk(scope, d.MessageID, d.Index) {
		return nil, row.Effects{}, nil
	}
	turnID, reply, err := chunkTurn(st, src, scope, d)
	if err != nil {
		return nil, row.Effects{}, err
	}
	rowValue, err := ledger.NewRow(ledger.KindAssistantText, turnID, scope, ledger.AssistantText{
		MessageID: d.MessageID, Index: d.Index, Final: d.Final, Text: d.Text, Reply: reply,
	})
	if err != nil {
		return nil, row.Effects{}, err
	}
	live := &delta.RowDraftDelta{
		TurnID: turnID, Scope: scope, ID: d.MessageID, Kind: delta.KindAnswer,
		Index: d.Index, Numbered: true, Text: d.Text,
	}
	return []ledger.Row{rowValue}, row.Effects{Live: live}, nil
}

func chunkTurn(
	st ledger.State,
	src row.Source,
	scope string,
	d *model.MessageDelta,
) (
	turnID string,
	reply string,
	err error,
) {
	turnID, known := st.MessageTurn(scope, d.MessageID)
	if known {
		return turnID, "", nil
	}
	turnID, ok := turn.For(st, src, scope, d.TurnID)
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
	d *model.MessageDelta,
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
	d *model.MessageDelta,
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
	ev model.CanonicalEvent,
	src row.Source,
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
		turnID, ok = turn.For(st, src, scope, c.TurnID)
	}
	if !ok {
		return nil, errNoTurn
	}
	row, err := ledger.NewRow(ledger.KindAssistantText, turnID, scope, ledger.AssistantText{
		MessageID: c.MessageID, Index: ledger.IndexComplete, Text: c.Text, Phase: c.Phase,
	})
	return []ledger.Row{row}, err
}
