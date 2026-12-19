package extension

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

func (e *Extension) Pending(
	owner extension.ID,
	timeout time.Duration,
	onTimeout []byte,
	topic string,
) string {
	return e.continuations.Pending(owner, timeout, onTimeout, topic)
}

func (e *Extension) Complete(
	owner extension.ID,
	waitID string,
	value []byte,
) error {
	return e.continuations.Complete(owner, waitID, value)
}

func (e *Extension) Fail(
	owner extension.ID,
	waitID string,
	reason string,
) error {
	return e.continuations.Fail(owner, waitID, reason)
}
