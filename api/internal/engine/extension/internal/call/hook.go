package call

import (
	"github.com/char2cs/crowbar/api/internal/domain"
)

type Hook interface {
	RenameAction(
		owner domain.ExtensionID,
	) (
		action string,
		declared bool,
	)
	IconAction(
		owner domain.ExtensionID,
	) (
		action string,
		declared bool,
	)
	RetryAction(
		owner domain.ExtensionID,
	) (
		action string,
		declared bool,
	)
}
