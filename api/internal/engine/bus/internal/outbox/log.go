package outbox

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
)

type Log interface {
	Append(
		ctx context.Context,
		fact port.Fact,
	) error
}
