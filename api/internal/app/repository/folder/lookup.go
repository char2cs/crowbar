package folder

import (
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/lookup"
)

type Lookup = lookup.Lookup

var (
	ErrUnknownFolder = lookup.ErrUnknownFolder
	ErrUnknownThread = lookup.ErrUnknownThread
)

func (r *Repository) Lookup() Lookup {
	return lookup.New(r.rows)
}
