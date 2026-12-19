package adopt

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
)

type Finisher interface {
	Finish(
		space locale.Space,
		stored folder.Stored,
		top string,
	) error
}
