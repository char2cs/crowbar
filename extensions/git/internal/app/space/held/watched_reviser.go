package held

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type watchedReviser struct {
	folder.Reviser
	folders *Folders
}

func (w watchedReviser) SetIgnorePatterns(
	space string,
	key string,
	patterns []string,
) error {
	defer w.folders.drop(space)
	return w.Reviser.SetIgnorePatterns(space, key, patterns)
}

func (w watchedReviser) SetState(
	space string,
	key string,
	state spec.State,
) error {
	defer w.folders.drop(space)
	return w.Reviser.SetState(space, key, state)
}

func (w watchedReviser) Move(
	space string,
	key string,
	parent string,
) error {
	defer w.folders.drop(space)
	return w.Reviser.Move(space, key, parent)
}

func (w watchedReviser) Relabel(
	space string,
	key string,
	label string,
) error {
	defer w.folders.drop(space)
	return w.Reviser.Relabel(space, key, label)
}
