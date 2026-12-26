package threadmapper

import (
	modelthreadview "github.com/char2cs/crowbar/api/internal/app/model/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func RecordView(
	record agent.Thread,
) modelthreadview.View {
	view := modelthreadview.ViewOf(recordChat(record), modelthreadview.Facts{Space: record.SpaceID})
	if record.State == string(threadview.Failed) {
		view.State, view.Reason = record.State, record.Reason
	}
	return view
}

func recordChat(
	record agent.Thread,
) chat.Chat {
	return chat.Chat{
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
