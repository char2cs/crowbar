package run

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/port"
)

type Session interface {
	Deps() lifecycle.Deps
	Tree(space string) (
		folders lifecycle.Tree,
		err error,
	)
	Open(
		space string,
		j lifecycle.Job,
	) (
		operation port.Operation,
		err error,
	)
	Finish(
		space string,
		j lifecycle.Job,
		operation port.Operation,
		note string,
		cause error,
	) error
	Ready(
		space string,
		keys []string,
	) error
}
