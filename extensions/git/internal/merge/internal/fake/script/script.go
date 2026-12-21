package script

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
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
