package rename

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/record"
)

type Renaming struct {
	Space string
	Key   string
	Root  string
	Path  string
	Spec  record.Spec
}
