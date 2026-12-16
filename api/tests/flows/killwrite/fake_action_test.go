package killwrite_test

import "net/http"

const (
	idAddRepo = "git.add-repo"
	idNewWork = "git.new-thread"
	idRemove  = "git.remove-done"
	idDiscard = "git.discard-done"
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
	case idAddRepo:
		if !d.behaviour.NoRepo {
			held.Folders = append(held.Folders, fakeFolder{ID: repoID, Owner: gitOwner, OwnerKey: repoID})
		}
	case idNewWork:
		made := d.worktree()
		held.Folders = append(held.Folders, made)
		if !d.behaviour.NoThread {
			d.addThread(held, d.store.state.next(threadPrefix), made.ID)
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
