package refresh

import (
	"github.com/char2cs/crowbar/extensions/git/internal/status"
)

type Statuses interface {
	Read(
		dir string,
		base string,
	) (
		snap status.Snapshot,
		err error,
	)
}
