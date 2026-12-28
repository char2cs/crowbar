package refresh

import (
	porcelain "github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
)

type Statuses interface {
	IgnoredFlag(repo string) (
		flag string,
		err error,
	)
	Read(
		dir string,
		base string,
		ignored string,
		each func(entry porcelain.Entry),
	) (
		snap porcelain.Snapshot,
		err error,
	)
}
