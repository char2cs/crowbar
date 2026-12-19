package adopt

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
)

type Finisher interface {
	Finish(
		space locale.Space,
		stored store.Stored,
		top string,
	) error
}
