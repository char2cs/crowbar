package stamp

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type Marker interface {
	Mark(
		space string,
		stored store.Stored,
		top string,
	) error
}
