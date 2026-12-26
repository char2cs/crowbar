package retrial

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Extensions interface {
	RetryAction(
		owner extension.ID,
	) (
		action string,
		declared bool,
	)
}
