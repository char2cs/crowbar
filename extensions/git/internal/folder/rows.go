package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type Rows interface {
	Offer(
		space string,
		stored store.Entry,
	)
	OfferListed(
		space string,
		stored store.Entry,
		worktrees []repo.Worktree,
	)
}
