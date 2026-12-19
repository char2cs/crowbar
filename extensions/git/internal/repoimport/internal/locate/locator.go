package locate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

type Locator interface {
	RepoFolder(
		space string,
		key string,
	) (
		stored folder.Stored,
		err error,
	)
}
