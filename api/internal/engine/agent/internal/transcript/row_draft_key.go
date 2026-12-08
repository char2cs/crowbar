package transcript

import "github.com/char2cs/crowbar/api/internal/domain/ledger"

type rowDraftKey struct {
	runnerID string
	turnID   string
	scope    string
	id       string
	kind     string
}

func (k rowDraftKey) frame(
	n int,
	text string,
) ledger.FeedDelta {
	stream := k.kind
	if stream == KindAnswer {
		stream = StreamAnswer
	}
	return ledger.FeedDelta{
		ID: k.id, TurnID: k.turnID, Scope: k.scope, Stream: stream, N: n, Text: text, Replace: true,
	}
}

func (k rowDraftKey) recorded(
	st ledger.State,
) bool {
	switch k.kind {
	case KindAnswer:
		return st.HasChunk(k.scope, k.id, ledger.IndexComplete)
	case KindToolOutput:
		posted := st.HasToolPhase(k.scope, k.id, ledger.ToolPost)
		return posted || st.HasToolPhase(k.scope, k.id, ledger.ToolFail)
	}
	return false
}
