package extension

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func (e *Extension) Pending(
	owner domain.ExtensionID,
	timeout time.Duration,
	onTimeout []byte,
	topic string,
) string {
	return e.continuations.Pending(owner, timeout, onTimeout, topic)
}

func (e *Extension) Complete(
	owner domain.ExtensionID,
	waitID string,
	value []byte,
) error {
	return e.continuations.Complete(owner, waitID, value)
}

func (e *Extension) Fail(
	owner domain.ExtensionID,
	waitID string,
	reason string,
) error {
	return e.continuations.Fail(owner, waitID, reason)
}
