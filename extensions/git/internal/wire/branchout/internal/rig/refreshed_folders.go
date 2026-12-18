package rig

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

type refreshedFolders struct {
	Keys    []string
	Failure error
}

func (r *refreshedFolders) Refresh(
	_ string,
	stored folder.Stored,
) error {
	r.Keys = append(r.Keys, stored.Spec.Key)
	return r.Failure
}
