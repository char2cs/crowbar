package constraint

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type Store struct {
	Editing interface {
		Set(
			ctx context.Context,
			extension string,
			folder string,
			rules []Rule,
		) error

		Clear(
			ctx context.Context,
			extension string,
			folder string,
		) error
	}
	Reading interface {
		Constraints(
			ctx context.Context,
			extension string,
			folder string,
		) (
			rules []Rule,
			err error,
		)
	}
	Dropping interface {
		DropExtension(
			ctx context.Context,
			extension string,
		) error

		DropFileWrite(
			ctx context.Context,
			extension string,
			covered func(folder string) bool,
		) error
	}
}

func New(
	records store.Keyed[Record, string],
) Store {
	held := newRuleStore(records)
	return Store{Editing: held, Reading: held, Dropping: held}
}
