package script

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type Listing struct {
	Stored  []store.Stored
	Failure error
}

func (s Listing) List(string) (
	folders []store.Stored,
	err error,
) {
	return s.Stored, s.Failure
}
