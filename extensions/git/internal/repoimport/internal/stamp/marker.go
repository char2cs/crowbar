package stamp

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

type Marker interface {
	Mark(
		space string,
		stored folder.Stored,
		top string,
	) error
}
