package repoimport

import (
	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

func (s *Service) repoFolder(
	space string,
	key string,
) (
	stored store.Stored,
	err error,
) {
	owner, isOwned := folderowner.ParseKey(key)
	if !isOwned || owner.Kind != folderowner.KindRepo {
		return store.Stored{}, RefusedError{Reason: reasonNoRepo}
	}
	stored, found, err := s.stored(space, key)
	if err != nil {
		return store.Stored{}, err
	}
	if !found {
		return store.Stored{}, RefusedError{Reason: reasonNoRepo}
	}
	return stored, nil
}
