package callhost

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type CallsOpener interface {
	Pending(
		owner extension.ID,
		timeout time.Duration,
		onTimeout []byte,
		topic string,
	) string
	List(
		owner extension.ID,
		topic string,
	) []string
}
