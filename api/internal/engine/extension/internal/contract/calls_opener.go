package contract

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type CallsOpener interface {
	Pending(
		owner domain.ExtensionID,
		timeout time.Duration,
		onTimeout []byte,
		topic string,
	) string
	List(
		owner domain.ExtensionID,
		topic string,
	) []string
}
