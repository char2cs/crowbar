package signal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type Emitter interface {
	Emit(
		ctx context.Context,
		tx any,
		fact event.Fact,
	) error
}
