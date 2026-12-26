package handler

import (
	"net/http"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/model"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/wire"
)

const (
	idAddRepo = "git.add-repo"
	idRemove  = "git.remove-done"
	idDiscard = "git.discard-done"
	idCreate  = "workflow.create"
	repoID    = "repo"
)

func (d *threadHandlers) action(
	w http.ResponseWriter,
	r *http.Request,
) error {
	if d.Behaviour.Refuse {
		return serving.ErrRefused
	}
	body, err := wire.Decode[struct {
		ID       string `json:"id"`
		SpaceID  string `json:"spaceId"`
		FolderID string `json:"folderId"`
	}](r)
	if err != nil {
		return err
	}
	held, err := d.Store.State.Space(body.SpaceID)
	if err != nil {
		return err
	}
	switch body.ID {
	case idCreate:
		if !d.Behaviour.NoFolder {
			held.Folders = append(held.Folders, model.ExtensionFolder(r.PathValue("ext"), held.ID))
		}
	case idAddRepo:
		if !d.Behaviour.NoRepo {
			held.Folders = append(held.Folders, model.Folder{ID: repoID, Owner: gitOwner, OwnerKey: repoID})
		}
	case idRemove:
		held.DropFolders(func(candidate model.Folder) bool { return candidate.Owner == gitOwner })
	case idDiscard:
		held.DropFolders(func(candidate model.Folder) bool { return candidate.ID == body.FolderID })
	}
	if err = d.Store.Commit(); err != nil {
		return err
	}
	return wire.Ack(w)
}
