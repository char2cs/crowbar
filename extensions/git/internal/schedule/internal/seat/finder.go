package seat

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

type Finder interface {
	Of(
		space string,
		thread string,
	) (
		folder row.Folder,
		found bool,
		err error,
	)
}
