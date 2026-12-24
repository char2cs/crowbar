package refresh

import (
	porcelain "github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
)

type Statuses interface {
	IgnoredFlag(repo string) (
		flag string,
		err error,
	)
	ReadWith(
		dir string,
		base string,
		ignored string,
	) (
		snap porcelain.Snapshot,
		err error,
	)
}
