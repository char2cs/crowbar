package write

import (
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/icon"
)

func New(
	creates Creates,
	renames Renames,
	icons icon.IconChanger,
) Writer {
	return &writeService{creates: creates, renames: renames, icons: icons}
}
