package port

import (
	porcelain "github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
)

type StatusReader interface {
	Work(dir string) (
		work porcelain.Work,
		err error,
	)
	Changed(
		dir string,
		commit string,
	) (
		changed bool,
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
