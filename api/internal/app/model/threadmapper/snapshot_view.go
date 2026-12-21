package threadmapper

import (
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func SnapshotView(
	snapshot agent.ThreadSnapshot,
) model.ThreadView {
	conversation, _ := snapshot.Conversation()
	facts := model.ThreadFacts{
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
		facts.LiveRunner = &model.ThreadRunnerFacts{
			ID:              snapshot.Live.ID,
			ProviderID:      snapshot.Live.ProviderID,
			TerminalSession: snapshot.Live.TerminalSession,
			ReportedModel:   snapshot.Live.ReportedModel,
			LaunchModel:     snapshot.Live.LaunchModel,
			ReportedEffort:  snapshot.Live.ReportedEffort,
			LaunchEffort:    snapshot.Live.LaunchEffort,
		}
	}
	return model.ThreadViewOf(recordChat(snapshot.Record), facts)
}
