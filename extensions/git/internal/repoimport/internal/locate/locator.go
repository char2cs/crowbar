package locate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type Locator interface {
	RepoFolder(
		space string,
		key string,
	) (
		stored store.Stored,
		err error,
	)
}
