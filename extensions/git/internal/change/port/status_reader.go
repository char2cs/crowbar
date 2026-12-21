package port

import (
	porcelain "github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
)

type StatusReader interface {
	Read(
		dir string,
		base string,
	) (
		snap porcelain.Snapshot,
		err error,
	)
	ForkPoint(
		dir string,
		base string,
	) (
		point porcelain.ForkPoint,
		err error,
	)
}
