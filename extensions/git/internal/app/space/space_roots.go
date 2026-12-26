package space

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/space"
)

type spaceRoots struct {
	spaces space.Port
}

func NewRoots(spaces space.Port) Roots {
	return spaceRoots{spaces: spaces}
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
