package script

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type Listing struct {
	Stored  []store.Entry
	Failure error
}

func (s Listing) List(string) (
	folders []store.Entry,
	err error,
) {
	return s.Stored, s.Failure
}
