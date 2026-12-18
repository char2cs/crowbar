package rig

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

type StoredFolders struct {
	Stored  []folder.Stored
	Failure error
}

func (s StoredFolders) List(string) (
	folders []folder.Stored,
	err error,
) {
	return s.Stored, s.Failure
}
