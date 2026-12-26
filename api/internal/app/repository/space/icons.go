package space

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type Icons interface {
	SetImage(
		ctx context.Context,
		id string,
	) (
		space.Space,
		error,
	)
	SetEmoji(
		ctx context.Context,
		id string,
		emoji string,
	) (
		space.Space,
		error,
	)
	ClearIcon(
		ctx context.Context,
		id string,
	) (
		space.Space,
		error,
	)
}
