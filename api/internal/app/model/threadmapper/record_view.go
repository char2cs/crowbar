package threadmapper

import (
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func RecordView(
	record agent.Thread,
) model.ThreadView {
	return model.ThreadViewOf(recordChat(record), model.ThreadFacts{Space: record.SpaceID})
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
