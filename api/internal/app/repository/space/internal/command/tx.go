package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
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
	Delete(
		ctx context.Context,
		id string,
	) error
	Announce(
		ctx context.Context,
		name event.Name,
		s space.Space,
	) error
}
