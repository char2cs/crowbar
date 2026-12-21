package host

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
)

type Table struct {
	Serving interface {
		Ensure(
			id extension.ID,
			build func() (*Host, error),
		) (
			started *Host,
			err error,
		)

		Usage(
			id extension.ID,
		) (
			instances int,
			memory uint64,
		)
	}
	Retiring interface {
		Suspend(
			id extension.ID,
		) (
			resume func(),
			err error,
		)

		Take(
			id extension.ID,
		) (
			taken *Host,
			found bool,
		)

		TakeAll() (
			taken map[extension.ID]*Host,
		)
	}
	Leases processgate.ProcessLeases
}

func NewTable() Table {
	held := newHostTable()
	return Table{Serving: held, Retiring: held, Leases: held}
}
