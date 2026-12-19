package plan

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
)

type Teardown struct {
	Folder   tree.Folder
	Owned    string
	Forced   bool
	Reattach string
	Drop     string
}

func HasCheck(tds []Teardown) bool {
	return slices.ContainsFunc(tds, Teardown.Checks)
}

func (td Teardown) Checks() bool {
	return td.Owned != "" || td.Drop != ""
}
