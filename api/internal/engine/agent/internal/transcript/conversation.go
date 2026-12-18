package transcript

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

func boundSession(
	st ledger.State,
	provider string,
) string {
	if conversation, ok := st.Conversation(provider); ok && conversation.State == ledger.ConversationBound {
		return conversation.SessionID
	}
	return ""
}

func namesAnotherConversation(
	bound string,
	ev canonical.Event,
	channel session.Channel,
) bool {
	quiet := ev.SessionID == "" || ev.Kind == hook.SessionStart && channel != session.ChannelAPI
	if quiet {
		return false
	}
	return bound != "" && ev.SessionID != bound
}

func awaitsBind(
	st ledger.State,
	ev canonical.Event,
) bool {
	if ev.Kind == hook.Permission || ev.Kind == hook.Elicitation {
		return false
	}
	return startingSubagent(st)
}

func handsBackUnbound(
	st ledger.State,
	ev canonical.Event,
) bool {
	unnamed := ev.Kind != hook.SubagentResult || ev.Subagent == nil || ev.Subagent.ID == ""
	if unnamed {
		return false
	}
	_, bound := st.SubagentOf(ev.Subagent.ID)
	return !bound && startingSubagent(st)
}

func startingSubagent(
	st ledger.State,
) bool {
	return slices.ContainsFunc(st.Subagents(), func(subagent ledger.Subagent) bool {
		return subagent.Status == ledger.SubagentStarting
	})
}
