package script

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

type Listing struct {
	Stored  []folder.Stored
	Failure error
}

func (s Listing) List(string) (
	folders []folder.Stored,
	err error,
) {
	return s.Stored, s.Failure
}
