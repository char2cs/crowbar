package mergescript

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

const (
	MainBranch    = "main"
	FeatBranch    = "feat"
	SquashSubject = "Squash merge feat"
	FileMode      = 0o600
	DirMode       = 0o750
)

type Script struct {
	Merge          cli.Result
	Abort          cli.Result
	Marker         string
	Unmerged       bool
	UnmergedBefore bool
	Existing       []string
	Failures       map[string]error
}
