package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

type DeliverExtensions interface {
	Event(
		ctx context.Context,
		id extension.ID,
		eventID string,
		name string,
		payload string,
		call shape.CallContext,
	) error
	Signal(
		ctx context.Context,
		id extension.ID,
		name string,
		target string,
		payload string,
		call shape.CallContext,
	) error
	Announce(
		ctx context.Context,
		id extension.ID,
		eventID string,
		name string,
		payload string,
	) error
	Admits(
		ctx context.Context,
		subscriber extension.ID,
		name string,
	) (
		bool,
		error,
	)
}
