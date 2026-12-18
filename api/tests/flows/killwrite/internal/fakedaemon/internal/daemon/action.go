package daemon

import (
	"net/http"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/internal/wire"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/internal/world"
)

const (
	idAddRepo = "git.add-repo"
	idRemove  = "git.remove-done"
	idDiscard = "git.discard-done"
	idCreate  = "workflow.create"
	repoID    = "repo"
)

func (d *FakeDaemon) action(
	w http.ResponseWriter,
	r *http.Request,
) error {
	if d.Behaviour.Refuse {
		return errRefused
	}
	body, err := wire.Decode[struct {
		ID       string `json:"id"`
		SpaceID  string `json:"spaceId"`
		FolderID string `json:"folderId"`
	}](r)
	if err != nil {
		return err
	}
	held, err := d.Store.state.Space(body.SpaceID)
	if err != nil {
		return err
	}
	switch body.ID {
	case idCreate:
		if !d.Behaviour.NoFolder {
			held.Folders = append(held.Folders, world.ExtensionFolder(r.PathValue("ext"), held.ID))
		}
	case idAddRepo:
		if !d.Behaviour.NoRepo {
			held.Folders = append(held.Folders, world.FakeFolder{ID: repoID, Owner: gitOwner, OwnerKey: repoID})
		}
	case idRemove:
		held.DropFolders(func(candidate world.FakeFolder) bool { return candidate.Owner == gitOwner })
	case idDiscard:
		held.DropFolders(func(candidate world.FakeFolder) bool { return candidate.ID == body.FolderID })
	}
	if err = d.Store.commit(); err != nil {
		return err
	}
	return wire.Ack(w)
}
