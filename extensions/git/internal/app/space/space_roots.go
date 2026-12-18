package space

import "github.com/char2cs/crowbar/extensions/git/internal/host/space"

type SpaceRoots struct {
	Spaces *space.Port
}

func (r SpaceRoots) Roots(spaceID string) (
	roots []string,
	err error,
) {
	found, err := r.Spaces.Get(spaceID)
	if err != nil {
		return nil, err
	}
	return []string{found.Root}, nil
}
