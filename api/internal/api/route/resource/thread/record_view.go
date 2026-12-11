package thread

import (
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func viewOfRecord(
	record agent.Thread,
) model.ThreadView {
	return model.ThreadViewOf(chatOf(record), model.ThreadFacts{Space: record.SpaceID})
}

func viewsOfRecords(
	records []agent.Thread,
) (
	views []model.ThreadView,
) {
	views = make([]model.ThreadView, 0, len(records))
	for _, record := range records {
		views = append(views, viewOfRecord(record))
	}
	return views
}

func viewOfSnapshot(
	snapshot agent.ThreadSnapshot,
) model.ThreadView {
	conversation, _ := snapshot.Conversation()
	return model.ThreadViewOf(chatOf(snapshot.Record), model.ThreadFacts{
		Space:             snapshot.Record.SpaceID,
		LiveRunner:        runnerFactsOf(snapshot),
		AttachedSessionID: snapshot.AttachedSessionID,
		TerminalWait:      snapshot.TerminalWait,
		Conversation:      conversation,
		PendingMove:       snapshot.Ledger.PendingMove,
		Working:           snapshot.Ledger.Busy,
		Version:           snapshot.Version,
		Phase:             string(snapshot.Phase),
	})
}

func runnerFactsOf(
	snapshot agent.ThreadSnapshot,
) *model.ThreadRunnerFacts {
	live := snapshot.Live
	if live == nil {
		return nil
	}
	return &model.ThreadRunnerFacts{
		ID:              live.ID,
		ProviderID:      live.ProviderID,
		TerminalSession: live.TerminalSession,
		ReportedModel:   live.ReportedModel,
		LaunchModel:     live.LaunchModel,
		ReportedEffort:  live.ReportedEffort,
		LaunchEffort:    live.LaunchEffort,
	}
}

func chatOf(
	record agent.Thread,
) domain.Chat {
	return domain.Chat{
		ID:                      record.ID,
		Title:                   record.Title,
		TitleLocked:             record.TitleLocked,
		CreatedAt:               record.CreatedAt,
		Model:                   record.Model,
		Effort:                  record.Effort,
		PermissionLevel:         record.PermissionLevel,
		PermissionLevelExplicit: record.PermissionLevelExplicit,
		Surface:                 record.Surface,
		ProviderID:              record.ProviderID,
	}
}
