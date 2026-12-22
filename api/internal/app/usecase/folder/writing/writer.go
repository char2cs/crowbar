package writing

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
)

type Writer interface {
	Create(
		ctx context.Context,
		in CreateInput,
	) (
		created folderview.View,
		err error,
	)
	Rename(
		ctx context.Context,
		space string,
		id string,
		label string,
	) error
}
