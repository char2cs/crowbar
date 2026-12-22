package structure

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type RenameExtensions interface {
	RenameAction(
		owner extension.ID,
	) (
		action string,
		declared bool,
	)
}
