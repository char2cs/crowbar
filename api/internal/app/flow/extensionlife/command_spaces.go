package extensionlife

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type CommandSpaces interface {
	List(
		ctx context.Context,
	) (
		[]space.Space,
		error,
	)
}
