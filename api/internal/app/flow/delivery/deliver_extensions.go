package delivery

import (
	"context"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

type DeliverExtensions interface {
	Event(
		ctx context.Context,
		id domainextension.ID,
		eventID string,
		name string,
		payload string,
		call extension.CallContext,
	) error
	Signal(
		ctx context.Context,
		id domainextension.ID,
		name string,
		target string,
		payload string,
		call extension.CallContext,
	) error
}
