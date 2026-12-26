package toggle

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type Rows interface {
	Offer(
		space string,
		stored store.Entry,
	)
}
