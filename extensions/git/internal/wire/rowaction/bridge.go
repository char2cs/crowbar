package rowaction

import (
	folderrepo "github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	folderstore "github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type Bridge interface {
	Written(folder spec.Folder)
	Offer(
		space string,
		stored folderstore.Entry,
	)
	OfferListed(
		space string,
		stored folderstore.Entry,
		worktrees []folderrepo.Worktree,
	)
}
