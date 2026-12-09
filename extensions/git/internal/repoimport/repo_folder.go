package repoimport

import "github.com/char2cs/crowbar/extensions/git/internal/folder"

func (s *Service) repoFolder(
	space string,
	key string,
) (
	stored folder.Stored,
	err error,
) {
	owner, isOwned := folder.ParseKey(key)
	if !isOwned || owner.Kind != folder.KindRepo {
		return folder.Stored{}, RefusedError{Reason: reasonNoRepo}
	}
	stored, found, err := s.stored(space, key)
	if err != nil {
		return folder.Stored{}, err
	}
	if !found {
		return folder.Stored{}, RefusedError{Reason: reasonNoRepo}
	}
	return stored, nil
}
