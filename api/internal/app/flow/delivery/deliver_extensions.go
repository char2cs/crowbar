package delivery

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

type DeliverExtensions interface {
	Event(
		ctx context.Context,
		id domain.ExtensionID,
		eventID string,
		name string,
		payload string,
		call extension.CallContext,
	) error
	Signal(
		ctx context.Context,
		id domain.ExtensionID,
		name string,
		target string,
		payload string,
		call extension.CallContext,
	) error
}
