package call

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Wait interface {
	Pending(
		owner domain.ExtensionID,
		timeout time.Duration,
		onTimeout []byte,
		topic string,
	) string
	Complete(
		owner domain.ExtensionID,
		waitID string,
		value []byte,
	) error
	Fail(
		owner domain.ExtensionID,
		waitID string,
		reason string,
	) error
}
