package killwrite_test

import "net/http"

const (
	idAddRepo = "git.add-repo"
	idRemove  = "git.remove-done"
	idDiscard = "git.discard-done"
	idCreate  = "workflow.create"
	repoID    = "repo"
)

func (d *fakeDaemon) action(
	w http.ResponseWriter,
	r *http.Request,
) error {
	if d.behaviour.Refuse {
		return errRefused
	}
	body, err := decode[struct {
		ID       string `json:"id"`
		SpaceID  string `json:"spaceId"`
		FolderID string `json:"folderId"`
	}](r)
	if err != nil {
		return err
	}
	held, err := d.store.state.space(body.SpaceID)
	if err != nil {
		return err
	}
	switch body.ID {
	case idCreate:
		if !d.behaviour.NoFolder {
			held.Folders = append(held.Folders, extensionFolder(r.PathValue("ext"), held.ID))
		}
	case idAddRepo:
		if !d.behaviour.NoRepo {
			held.Folders = append(held.Folders, fakeFolder{ID: repoID, Owner: gitOwner, OwnerKey: repoID})
		}
	case idRemove:
		held.dropFolders(func(candidate fakeFolder) bool { return candidate.Owner == gitOwner })
	case idDiscard:
		held.dropFolders(func(candidate fakeFolder) bool { return candidate.ID == body.FolderID })
	}
	if err = d.store.commit(); err != nil {
		return err
	}
	return ack(w)
}
