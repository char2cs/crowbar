package killwrite

import (
	"errors"
)

const (
	gitExtension  = "git"
	actionPathFmt = "/v1/ext/%s/action"
	actionCreate  = "workflow.create"
	originUser    = "user"
	actionAddRepo = "git.add-repo"
	actionDiscard = "git.discard-done"
	actionRemove  = "git.remove-done"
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

func folderAction(
	id string,
	folder string,
) action {
	return action{Extension: gitExtension, ID: id, FolderID: folder, Values: map[string]string{folderKey: folder}}
}
