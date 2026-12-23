package outbox

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event/journal"
)

type Log interface {
	Append(
		ctx context.Context,
		facts ...journal.LogFact,
	) error
}
