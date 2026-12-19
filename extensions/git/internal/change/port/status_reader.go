package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/status"
)

type StatusReader interface {
	Read(
		dir string,
		base string,
	) (
		snap status.Snapshot,
		err error,
	)
	ForkPoint(
		dir string,
		base string,
	) (
		point status.ForkPoint,
		err error,
	)
}
