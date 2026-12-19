package locate

import (
	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/reject"
)

const reasonNoRepo = "no such repository in this Space"

func (s *Locator) RepoFolder(
	space string,
	key string,
) (
	stored store.Stored,
	err error,
) {
	owner, isOwned := domainowner.ParseKey(key)
	if !isOwned || owner.Kind != domainowner.KindRepo {
		return store.Stored{}, reject.RefusedError{Reason: reasonNoRepo}
	}
	stored, found, err := s.Stored(space, key)
	if err != nil {
		return store.Stored{}, err
	}
	if !found {
		return store.Stored{}, reject.RefusedError{Reason: reasonNoRepo}
	}
	return stored, nil
}
