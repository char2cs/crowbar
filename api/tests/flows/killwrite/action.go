package killwrite

import (
	"errors"
)

const (
	gitExtension  = "git"
	actionPath    = "/v1/ext/git/action"
	originUser    = "user"
	actionAddRepo = "git.add-repo"
	actionNew     = "git.new-thread"
	actionDiscard = "git.discard-done"
	actionRemove  = "git.remove-done"
	whereKey      = "where"
	whereNew      = "new-branch"
	branchName    = "killwrite-branch"
	folderKey     = "folder"
)

var (
	ErrNoRepo   = errors.New("killwrite: the space holds no repository folder")
	ErrNoThread = errors.New("killwrite: the space holds no thread")
)

type action struct {
	ID       string            `json:"id"`
	Values   map[string]string `json:"values,omitempty"`
	Origin   string            `json:"origin"`
	SpaceID  string            `json:"spaceId,omitempty"`
	FolderID string            `json:"folderId,omitempty"`
}

func newBranchAction(
	repo string,
) action {
	return action{ID: actionNew, FolderID: repo, Values: map[string]string{whereKey: whereNew, nameKey: branchName}}
}

func folderAction(
	id string,
	folder string,
) action {
	return action{ID: id, FolderID: folder, Values: map[string]string{folderKey: folder}}
}
