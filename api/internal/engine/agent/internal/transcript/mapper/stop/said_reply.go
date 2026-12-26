package stop

import (
	"strings"

	ledgermessage "github.com/char2cs/crowbar/api/internal/domain/ledger/message"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest/delta"
)

func withReply(
	st modelledger.State,
	turnID string,
	reply string,
	said []delta.RowDraftText,
) (
	[]delta.RowDraftText,
	string,
) {
	if n := len(said); n > 0 {
		said[n-1].Text = fuller(reply, said[n-1].Text)
		return said, said[n-1].ID
	}
	last, hasLast := st.LastMessage(turnID)
	if hasLast && st.HasChunk("", last, ledgermessage.IndexComplete) {
		return afterWhole(st, turnID, reply, last)
	}
	if !hasLast {
		last = ledgermessage.ReplyID(turnID)
	}
	if reply == "" {
		return nil, last
	}
	return []delta.RowDraftText{{ID: last, Text: reply}}, last
}

func afterWhole(
	st modelledger.State,
	turnID string,
	reply string,
	last string,
) (
	[]delta.RowDraftText,
	string,
) {
	if _, _, replied := st.Reply(turnID); replied {
		return nil, last
	}
	rest := notYetSaid(reply, st.WholeText("", last))
	if rest == "" {
		return nil, last
	}
	id := ledgermessage.ReplyID(turnID)
	return []delta.RowDraftText{{ID: id, Text: rest}}, id
}

func notYetSaid(
	reply string,
	whole string,
) string {
	trimmedReply, trimmedWhole := strings.TrimSpace(reply), strings.TrimSpace(whole)
	if strings.HasPrefix(trimmedWhole, trimmedReply) {
		return ""
	}
	if trimmedWhole != "" && strings.HasPrefix(trimmedReply, trimmedWhole) {
		return strings.TrimSpace(trimmedReply[len(trimmedWhole):])
	}
	return reply
}

func fuller(
	reply string,
	streamed string,
) string {
	if len(reply) > len(streamed) {
		return reply
	}
	return streamed
}
