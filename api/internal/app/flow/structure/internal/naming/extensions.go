package naming

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Extensions interface {
	RenameAction(
		owner extension.ID,
	) (
		action string,
		declared bool,
	)
}
