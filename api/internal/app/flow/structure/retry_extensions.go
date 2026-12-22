package structure

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type RetryExtensions interface {
	RetryAction(
		owner extension.ID,
	) (
		action string,
		declared bool,
	)
}
