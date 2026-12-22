package rowaction

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/host/space"
	"github.com/char2cs/crowbar/extensions/git/internal/rowaction/port"
)

type spaceRoots struct {
	spaces space.Port
}

func NewSpaces(spaces space.Port) port.Spaces {
	return spaceRoots{spaces: spaces}
}

func (s spaceRoots) Root(id string) (
	root string,
	err error,
) {
	found, err := s.spaces.Get(id)
	if err != nil {
		return "", fmt.Errorf("rowaction: space %s: %w", id, err)
	}
	return found.Root, nil
}
