package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type Tx interface {
	All(
		ctx context.Context,
	) (
		[]space.Space,
		error,
	)
	Save(
		ctx context.Context,
		s space.Space,
	) error
	Append(
		ctx context.Context,
		fact []byte,
	) error
}
