package folderwire

import (
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func ModelSpec(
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
		Parent:    model.FolderKey(scope.Text(wired.Parent)),
		Path:      heldPath(scope.Text(wired.Path)),
		Style:     style,
		State:     state,
		ForThread: thread.ID(scope.Text(wired.ForThread)),
	}, nil
}

func heldPath(
	path string,
) string {
	if path == "" {
		return ""
	}
	return filepath.Clean(path)
}

func Folder(
	stored folder.Folder,
	keys map[string]model.FolderKey,
) (
	wired wittypes.Folder,
) {
	return wittypes.Folder{
		Spec: wittypes.FolderSpec{
			SpaceId:   stored.Space,
			Key:       stored.OwnerKey,
			Parent:    scope.Optional(keys[stored.Parent]),
			Path:      scope.Optional(stored.Path),
			Style:     wireStyle(stored.Style),
			State:     wireState(stored.State),
			ForThread: scope.Optional(stored.ForThread()),
		},
		Id:       stored.ID,
		Rev:      stored.Rev,
		Detached: stored.Detached,
	}
}
