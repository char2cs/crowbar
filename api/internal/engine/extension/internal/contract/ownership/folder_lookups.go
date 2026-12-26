package ownership

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func FolderKeys(
	stored []folder.Folder,
) (
	keys map[string]model.FolderKey,
) {
	keys = make(map[string]model.FolderKey, len(stored))
	for _, one := range stored {
		keys[one.ID] = model.FolderKey(one.OwnerKey)
	}
	return keys
}

func FindFolder(
	stored []folder.Folder,
	key model.FolderKey,
) (
	found *folder.Folder,
) {
	index := slices.IndexFunc(stored, func(one folder.Folder) bool {
		return model.FolderKey(one.OwnerKey) == key
	})
	if index < 0 {
		return nil
	}
	return &stored[index]
}

func HeldPath(
	current *folder.Folder,
) (
	path string,
) {
	if current == nil {
		return ""
	}
	return current.Path
}

func HeldThread(
	current *folder.Folder,
) (
	threadID thread.ID,
) {
	if current == nil {
		return ""
	}
	return current.ForThread()
}
