package event

import (
	"cmp"
	"fmt"

	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"

	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest/delta"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/hook"
)

var errNoTurn = fmt.Errorf("transcript: a message of no turn: %w", hook.ErrNotRecorded)

func MapText(
	st modelledger.State,
	ev canonical.Event,
	src ingest.Source,
) (
	[]modelledger.Row,
	ingest.Effects,
	error,
) {
	scope := ingest.SubagentScope(ev)
	if ev.Kind == canonical.HookMessageComplete {
		rows, err := mapComplete(st, ev, src, scope)
		return rows, ingest.Effects{}, err
	}
	eventDelta := ev.Delta
	if eventDelta == nil {
		return nil, ingest.Effects{}, nil
	}
	if ev.Kind == canonical.HookMessageDelta && eventDelta.Sequenced {
		return mapChunk(st, ev, src, scope)
	}
	return mapDraft(st, ev, src, scope)
}

func mapDraft(
	st modelledger.State,
	ev canonical.Event,
	src ingest.Source,
	scope string,
) (
	[]modelledger.Row,
	ingest.Effects,
	error,
) {
	d := ev.Delta
	turnID, _ := ingest.TurnFor(st, src, scope, d.TurnID)
	draft := delta.RowDraftDelta{TurnID: turnID, Scope: scope, ID: d.MessageID, Index: d.Index, Text: d.Text}
	switch ev.Kind {
	case canonical.HookReasoningDelta:
		draft.Kind = delta.KindReasoning
	case canonical.HookToolOutputDelta:
		draft.Kind = delta.KindToolOutput
	case canonical.HookDiffUpdate:
		draft.Kind, draft.Replace = delta.KindDiff, true
	}
	if draft.Kind != delta.KindAnswer {
		draft.ID = cmp.Or(d.MessageID, d.TurnID)
	}
	unnamed := draft.ID == "" && draft.Kind == delta.KindAnswer
	empty := d.Text == "" && !draft.Replace
	if unnamed || empty {
		return nil, ingest.Effects{}, nil
	}
	return nil, ingest.Effects{Live: &draft}, nil
}

func mapChunk(
	st modelledger.State,
	ev canonical.Event,
	src ingest.Source,
	scope string,
) (
	[]modelledger.Row,
	ingest.Effects,
	error,
) {
	d := ev.Delta
	if d.MessageID == "" || st.HasChunk(scope, d.MessageID, d.Index) {
		return nil, ingest.Effects{}, nil
	}
	turnID, reply, err := chunkTurn(st, src, scope, d)
	if err != nil {
		return nil, ingest.Effects{}, err
	}
	rowValue, err := modelledger.NewRow(ledgerrow.KindAssistantText, turnID, scope, ledgermessage.AssistantText{
		MessageID: d.MessageID, Index: d.Index, Final: d.Final, Text: d.Text, Reply: reply,
	})
	if err != nil {
		return nil, ingest.Effects{}, err
	}
	live := &delta.RowDraftDelta{
		TurnID: turnID, Scope: scope, ID: d.MessageID, Kind: delta.KindAnswer,
		Index: d.Index, Numbered: true, Text: d.Text,
	}
	return []modelledger.Row{rowValue}, ingest.Effects{Live: live}, nil
}

func chunkTurn(
	st modelledger.State,
	src ingest.Source,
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
	turnID, ok := ingest.TurnFor(st, src, scope, d.TurnID)
	if !ok {
		return "", "", errNoTurn
	}
	turnID = endedReplyOf(st, scope, turnID, d)
	return turnID, joinedReply(st, scope, turnID, d), nil
}

func endedReplyOf(
	st modelledger.State,
	scope string,
	turnID string,
	d *canonical.MessageDelta,
) string {
	if scope != "" || d.Index != 0 {
		return turnID
	}
	if prev, reply, ok := st.ReplyBefore(turnID); ok && ledgermessage.Related(d.Text, reply) {
		return prev
	}
	return turnID
}

func joinedReply(
	st modelledger.State,
	scope string,
	turnID string,
	d *canonical.MessageDelta,
) string {
	id, text, has := st.Reply(turnID)
	continues := d.Index != 0 || ledgermessage.Related(d.Text, text)
	own := has && scope == ""
	if own && continues {
		return id
	}
	return ""
}

func mapComplete(
	st modelledger.State,
	ev canonical.Event,
	src ingest.Source,
	scope string,
) (
	[]modelledger.Row,
	error,
) {
	c := ev.Complete
	if c == nil || c.MessageID == "" {
		return nil, nil
	}
	if c.Text == "" {
		return nil, nil
	}
	if st.HasChunk(scope, c.MessageID, ledgermessage.IndexComplete) {
		return nil, nil
	}
	turnID, ok := st.MessageTurn(scope, c.MessageID)
	if !ok {
		turnID, ok = ingest.TurnFor(st, src, scope, c.TurnID)
	}
	if !ok {
		return nil, errNoTurn
	}
	row, err := modelledger.NewRow(ledgerrow.KindAssistantText, turnID, scope, ledgermessage.AssistantText{
		MessageID: c.MessageID, Index: ledgermessage.IndexComplete, Text: c.Text, Phase: c.Phase,
	})
	return []modelledger.Row{row}, err
}
