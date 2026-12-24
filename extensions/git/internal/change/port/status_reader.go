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
	Conflicts(
		dir string,
		base string,
	) (
		clashes bool,
		err error,
	)
	RebaseConflicts(
		dir string,
		base string,
	) (
		clashes bool,
		err error,
	)
	RevParse(
		dir string,
		rev string,
	) (
		commit string,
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
