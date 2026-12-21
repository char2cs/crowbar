package refresh

import (
	porcelain "github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
)

type Statuses interface {
	Read(
		dir string,
		base string,
	) (
		snap porcelain.Snapshot,
		err error,
	)
}
