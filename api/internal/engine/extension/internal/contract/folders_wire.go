package contract

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func modelSpec(
	wired wittypes.FolderSpec,
	operation string,
) (
	spec model.FolderSpec,
	err error,
) {
	style, err := modelStyle(wired.Style)
	if err != nil {
		return model.FolderSpec{}, err
	}
	state, err := modelState(wired.State, operation)
	if err != nil {
		return model.FolderSpec{}, err
	}
	return model.FolderSpec{
		SpaceID:   wired.SpaceId,
		Key:       model.FolderKey(wired.Key),
		Parent:    model.FolderKey(text(wired.Parent)),
		Path:      text(wired.Path),
		Style:     style,
		State:     state,
		ForThread: domain.ThreadID(text(wired.ForThread)),
	}, nil
}

func wireFolder(
	stored folder.Folder,
	keys map[string]model.FolderKey,
) (
	wired wittypes.Folder,
) {
	return wittypes.Folder{
		Spec: wittypes.FolderSpec{
			SpaceId:   stored.Space,
			Key:       stored.OwnerKey,
			Parent:    optional(keys[stored.Parent]),
			Path:      optional(stored.Path),
			Style:     wireStyle(stored.Style),
			State:     wireState(stored.State),
			ForThread: optional(stored.ForThread()),
		},
		Id:       stored.ID,
		Rev:      stored.Rev,
		Detached: stored.Detached,
	}
}

func folderKeys(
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

func findFolder(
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

func heldPath(
	current *folder.Folder,
) (
	path string,
) {
	if current == nil {
		return ""
	}
	return current.Path
}

func heldThread(
	current *folder.Folder,
) (
	thread domain.ThreadID,
) {
	if current == nil {
		return ""
	}
	return current.ForThread()
}
