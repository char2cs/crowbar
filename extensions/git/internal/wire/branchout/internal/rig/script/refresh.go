package script

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type Refresh struct {
	Keys    []string
	Failure error
}

func (r *Refresh) Refresh(
	_ string,
	stored store.Stored,
) error {
	r.Keys = append(r.Keys, stored.Spec.Key)
	return r.Failure
}
