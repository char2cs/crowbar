package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

type Protector interface {
	Protect(
		space string,
		folder row.Folder,
	) (
		locked bool,
		err error,
	)
}
