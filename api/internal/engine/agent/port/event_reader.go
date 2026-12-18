package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type EventReader interface {
	Get(
		ctx context.Context,
		id string,
	) (
		domain.Chat,
		error,
	)
}
