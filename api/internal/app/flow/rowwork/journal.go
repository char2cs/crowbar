package rowwork

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

type Journal interface {
	Append(
		ctx context.Context,
		fact event.Fact,
	) error
}
