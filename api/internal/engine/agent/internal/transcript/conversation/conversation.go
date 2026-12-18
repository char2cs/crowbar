package conversation

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func BoundSession(
	st ledger.State,
	provider string,
) string {
	if conversation, ok := st.Conversation(provider); ok && conversation.State == ledger.ConversationBound {
		return conversation.SessionID
	}
	return ""
}

func NamesAnotherConversation(
	bound string,
	ev model.CanonicalEvent,
	channel model.Channel,
) bool {
	quiet := ev.SessionID == "" || ev.Kind == model.HookSessionStart && channel != model.ChannelAPI
	if quiet {
		return false
	}
	return bound != "" && ev.SessionID != bound
}

func AwaitsBind(
	st ledger.State,
	ev model.CanonicalEvent,
) bool {
	if ev.Kind == model.HookPermission || ev.Kind == model.HookElicitation {
		return false
	}
	return StartingSubagent(st)
}

func HandsBackUnbound(
	st ledger.State,
	ev model.CanonicalEvent,
) bool {
	unnamed := ev.Kind != model.HookSubagentResult || ev.Subagent == nil || ev.Subagent.ID == ""
	if unnamed {
		return false
	}
	_, bound := st.SubagentOf(ev.Subagent.ID)
	return !bound && StartingSubagent(st)
}

func StartingSubagent(
	st ledger.State,
) bool {
	return slices.ContainsFunc(st.Subagents(), func(subagent ledger.Subagent) bool {
		return subagent.Status == ledger.SubagentStarting
	})
}
