package outbox

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type Log interface {
	Append(
		ctx context.Context,
		fact event.LogFact,
	) error
}
