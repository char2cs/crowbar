package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/internal/spec"
)

type Reviser interface {
	SetIgnorePatterns(space string, key string, patterns []string) error
	SetState(space string, key string, state spec.State) error
	Move(space string, key string, parent string) error
}
