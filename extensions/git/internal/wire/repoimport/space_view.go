package repoimport

import (
	hostspace "github.com/char2cs/crowbar/extensions/git/internal/host/space"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
)

type spaceView struct {
	source Spaces
}

func (s spaceView) Get(id string) (
	space repoimport.Space,
	err error,
) {
	found, err := s.source.Get(id)
	if err != nil {
		return repoimport.Space{}, err
	}
	return spaceOf(found), nil
}

func (s spaceView) List() (listed []repoimport.Space) {
	for _, found := range s.source.List() {
		listed = append(listed, spaceOf(found))
	}
	return listed
}

func spaceOf(found hostspace.Space) repoimport.Space {
	return repoimport.Space{ID: found.ID, Name: found.Name, Root: found.Root}
}
