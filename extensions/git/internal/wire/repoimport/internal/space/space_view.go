package space

import (
	hostspace "github.com/char2cs/crowbar/extensions/git/internal/host/space"
	locale "github.com/char2cs/crowbar/extensions/git/internal/repoimport/locale"
)

type spaceView struct {
	Source Source
}

func (s spaceView) Get(id string) (
	space locale.Space,
	err error,
) {
	found, err := s.Source.Get(id)
	if err != nil {
		return locale.Space{}, err
	}
	return spaceOf(found), nil
}

func (s spaceView) List() (listed []locale.Space) {
	for _, found := range s.Source.List() {
		listed = append(listed, spaceOf(found))
	}
	return listed
}

func spaceOf(found hostspace.Space) locale.Space {
	return locale.Space{ID: found.ID, Name: found.Name, Root: found.Root}
}

func New(
	source Source,
) locale.Spaces {
	return spaceView{
		Source: source,
	}
}
