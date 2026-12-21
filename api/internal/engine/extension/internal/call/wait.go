package call

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Wait interface {
	Pending(
		owner extension.ID,
		timeout time.Duration,
		onTimeout []byte,
		topic string,
	) string
	Complete(
		owner extension.ID,
		waitID string,
		value []byte,
	) error
	Fail(
		owner extension.ID,
		waitID string,
		reason string,
	) error
}
