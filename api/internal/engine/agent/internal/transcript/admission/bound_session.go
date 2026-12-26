package admission

import (
	"slices"

	ledgersubagent "github.com/char2cs/crowbar/api/internal/domain/ledger/subagent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
)

func BoundSession(
	st modelledger.State,
	provider string,
) string {
	if conversation, ok := st.Conversation(provider); ok && conversation.State == session.ConversationBound {
		return conversation.SessionID
	}
	return ""
}

func NamesAnotherConversation(
	bound string,
	ev canonical.Event,
	channel model.Channel,
) bool {
	quiet := ev.SessionID == "" || ev.Kind == canonical.HookSessionStart && channel != model.ChannelAPI
	if quiet {
		return false
	}
	return bound != "" && ev.SessionID != bound
}

func AwaitsBind(
	st modelledger.State,
	ev canonical.Event,
) bool {
	if ev.Kind == canonical.HookPermission || ev.Kind == canonical.HookElicitation {
		return false
	}
	return StartingSubagent(st)
}

func HandsBackUnbound(
	st modelledger.State,
	ev canonical.Event,
) bool {
	unnamed := ev.Kind != canonical.HookSubagentResult || ev.Subagent == nil || ev.Subagent.ID == ""
	if unnamed {
		return false
	}
	_, bound := st.SubagentOf(ev.Subagent.ID)
	return !bound && StartingSubagent(st)
}

func StartingSubagent(
	st modelledger.State,
) bool {
	return slices.ContainsFunc(st.Subagents(), func(subagent ledgersubagent.Agent) bool {
		return subagent.Status == ledgersubagent.Starting
	})
}
