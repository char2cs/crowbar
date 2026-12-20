package call

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Hook interface {
	RenameAction(
		owner extension.ID,
	) (
		action string,
		declared bool,
	)
	IconAction(
		owner extension.ID,
	) (
		action string,
		declared bool,
	)
	RetryAction(
		owner extension.ID,
	) (
		action string,
		declared bool,
	)
}
