package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type EventLister interface {
	List(
		ctx context.Context,
	) (
		[]domain.Chat,
		error,
	)
	ListBySpace(
		ctx context.Context,
		spaceID string,
	) (
		[]domain.Chat,
		error,
	)
}
