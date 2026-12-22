package constraint

import (
	"context"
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
