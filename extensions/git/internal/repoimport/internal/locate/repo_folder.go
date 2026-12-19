package locate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/reject"
)

const reasonNoRepo = "no such repository in this Space"

func (s *Locator) RepoFolder(
	space string,
	key string,
) (
	stored folder.Stored,
	err error,
) {
	owner, isOwned := folder.ParseKey(key)
	if !isOwned || owner.Kind != folder.KindRepo {
		return folder.Stored{}, reject.RefusedError{Reason: reasonNoRepo}
	}
	stored, found, err := s.Stored(space, key)
	if err != nil {
		return folder.Stored{}, err
	}
	if !found {
		return folder.Stored{}, reject.RefusedError{Reason: reasonNoRepo}
	}
	return stored, nil
}
