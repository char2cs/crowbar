package relay

import (
	"encoding/json"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
)

func addressed(
	id extension.ID,
	fact event.Fact,
) bool {
	folderFacts := []event.Name{event.FolderCreated, event.FolderChanged, event.FolderDeleted}
	switch {
	case slices.Contains(folderFacts, fact.Name):
		return ownedFolder(id, fact)
	case fact.Name == event.SettingChanged:
		return setting.Key(fact.Target).OwnedBy(id)
	case fact.Name == event.PermissionGranted:
		return fact.Target == id.String()
	}
	return true
}

func ownedFolder(
	id extension.ID,
	fact event.Fact,
) bool {
	var record struct {
		Owner string `json:"owner"`
	}
	if json.Unmarshal(fact.Payload, &record) != nil {
		return false
	}
	return record.Owner == id.String()
}
