package presence

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type Emitter interface {
	Append(
		ctx context.Context,
		fact event.Fact,
	) error
}
