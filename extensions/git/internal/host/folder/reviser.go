package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

type Reviser interface {
	SetIgnorePatterns(space, key string, patterns []string) error
	SetState(space, key string, state spec.State) error
	Move(space, key, parent string) error
	Relabel(space, key, label string) error
}
