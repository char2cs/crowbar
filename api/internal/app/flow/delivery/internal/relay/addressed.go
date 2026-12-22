package relay

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
)

func addressed(
	id extension.ID,
	fact event.Fact,
) bool {
	switch fact.Name {
	case event.FolderCreated, event.FolderChanged, event.FolderDeleted:
		return ownedFolder(id, fact)
	case event.SettingChanged:
		return setting.Key(fact.Target).OwnedBy(id)
	case event.PermissionGranted:
		return fact.Target == id.String()
	default:
		return true
	}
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
