package seam

import (
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	dep "github.com/char2cs/crowbar/extensions/git/internal/merge/dep"
)

type Wires interface {
	Service() merge.Service
	Git() dep.Git
	Files() dep.Files
}
