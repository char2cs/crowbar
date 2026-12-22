package constraint

import (
	"context"
)

type Store interface {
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

	Constraints(
		ctx context.Context,
		extension string,
		folder string,
	) (
		rules []Rule,
		err error,
	)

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
