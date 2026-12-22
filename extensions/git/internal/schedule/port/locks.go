package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

type Locks interface {
	Protect(folder row.Folder) (
		locked bool,
		err error,
	)
}
