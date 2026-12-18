package emitter

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type PresenceEmitter interface {
	Append(
		ctx context.Context,
		fact event.Fact,
	) error
}
