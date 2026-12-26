package draft

import (
	"github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest/delta"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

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
) session.FeedDelta {
	stream := k.kind
	if stream == delta.KindAnswer {
		stream = delta.StreamAnswer
	}
	return session.FeedDelta{
		ID: k.id, TurnID: k.turnID, Scope: k.scope, Stream: stream, N: n, Text: text, Replace: true,
	}
}

func (k rowDraftKey) recorded(
	st modelledger.State,
) bool {
	switch k.kind {
	case delta.KindAnswer:
		return st.HasChunk(k.scope, k.id, message.IndexComplete)
	case delta.KindToolOutput:
		posted := st.HasToolPhase(k.scope, k.id, session.ToolPost)
		return posted || st.HasToolPhase(k.scope, k.id, tool.Fail)
	}
	return false
}
