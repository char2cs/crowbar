package app

import "github.com/char2cs/crowbar/extensions/git/internal/host/space"

type spaceRoots struct {
	spaces *space.Port
}

func (r spaceRoots) Roots(spaceID string) (
	roots []string,
	err error,
) {
	found, err := r.spaces.Get(spaceID)
	if err != nil {
		return nil, err
	}
	return []string{found.Root}, nil
}
