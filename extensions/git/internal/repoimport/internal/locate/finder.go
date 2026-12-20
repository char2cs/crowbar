package locate

import (
	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/reject"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/setup"
)

const reasonNoRepo = "no such repository in this Space"

func (s *finder) RepoFolder(
	space string,
	key string,
) (
	stored store.Entry,
	err error,
) {
	owner, isOwned := domainowner.ParseKey(key)
	if !isOwned || owner.Kind != domainowner.KindRepo {
		return store.Entry{}, reject.RefusedError{Reason: reasonNoRepo}
	}
	stored, found, err := s.lookup.Stored(space, key)
	if err != nil {
		return store.Entry{}, err
	}
	if !found {
		return store.Entry{}, reject.RefusedError{Reason: reasonNoRepo}
	}
	return stored, nil
}

type finder struct {
	lookup setup.Lookup
}

func New(lookup setup.Lookup) Locator {
	return &finder{lookup: lookup}
}
