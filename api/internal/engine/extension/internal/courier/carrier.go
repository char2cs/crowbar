package courier

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Carrier interface {
	Pause(owner extension.ID) time.Duration
	Carry(
		ctx context.Context,
		errand Errand,
	)
}
