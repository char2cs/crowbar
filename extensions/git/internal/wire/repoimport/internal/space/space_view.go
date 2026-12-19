package space

import (
	hostspace "github.com/char2cs/crowbar/extensions/git/internal/host/space"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/locale"
)

type SpaceView struct {
	Source Spaces
}

func (s SpaceView) Get(id string) (
	space locale.Space,
	err error,
) {
	found, err := s.Source.Get(id)
	if err != nil {
		return locale.Space{}, err
	}
	return spaceOf(found), nil
}

func (s SpaceView) List() (listed []locale.Space) {
	for _, found := range s.Source.List() {
		listed = append(listed, spaceOf(found))
	}
	return listed
}

func spaceOf(found hostspace.Space) locale.Space {
	return locale.Space{ID: found.ID, Name: found.Name, Root: found.Root}
}
