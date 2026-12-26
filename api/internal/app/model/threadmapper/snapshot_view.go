package threadmapper

import (
	"github.com/char2cs/crowbar/api/internal/app/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func SnapshotView(
	snapshot agent.ThreadSnapshot,
) threadview.View {
	conversation, _ := snapshot.Conversation()
	facts := threadview.Facts{
		Space:             snapshot.Record.SpaceID,
		AttachedSessionID: snapshot.AttachedSessionID,
		TerminalWait:      snapshot.TerminalWait,
		Conversation:      conversation,
		PendingMove:       snapshot.Ledger.PendingMove,
		Working:           snapshot.Ledger.Busy,
		Version:           snapshot.Version,
		Phase:             string(snapshot.Phase),
	}
	if snapshot.Live != nil {
		facts.LiveRunner = &threadview.RunnerFacts{
			ID:              snapshot.Live.ID,
			ProviderID:      snapshot.Live.ProviderID,
			TerminalSession: snapshot.Live.TerminalSession,
			ReportedModel:   snapshot.Live.ReportedModel,
			LaunchModel:     snapshot.Live.LaunchModel,
			ReportedEffort:  snapshot.Live.ReportedEffort,
			LaunchEffort:    snapshot.Live.LaunchEffort,
		}
	}
	return threadview.ViewOf(recordChat(snapshot.Record), facts)
}
