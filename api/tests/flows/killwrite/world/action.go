package world

import (
	"errors"
)

const (
	GitExtension  = "git"
	actionPathFmt = "/v1/ext/%s/action"
	actionCreate  = "workflow.create"
	originUser    = "user"
	actionAddRepo = "git.add-repo"
	ActionDiscard = "git.discard-done"
	ActionRemove  = "git.remove-done"
	folderKey     = "folder"
)

var (
	ErrNoRepo   = errors.New("killwrite: the space holds no repository folder")
	ErrNoThread = errors.New("killwrite: the space holds no thread")
)

type action struct {
	Extension string            `json:"-"`
	ID        string            `json:"id"`
	Values    map[string]string `json:"values,omitempty"`
	Origin    string            `json:"origin"`
	SpaceID   string            `json:"spaceId,omitempty"`
	FolderID  string            `json:"folderId,omitempty"`
}

func FolderAction(
	id string,
	folder string,
) action {
	return action{Extension: GitExtension, ID: id, FolderID: folder, Values: map[string]string{folderKey: folder}}
}
