package ancestry

import (
	changefolder "github.com/char2cs/crowbar/extensions/git/internal/change/folder"
)

type ChangeFolders interface {
	Find(
		space string,
		key string,
	) (
		found changefolder.Folder,
		ok bool,
		err error,
	)
	OwnedParent(
		space string,
		key string,
	) (
		parent changefolder.Folder,
		ok bool,
		err error,
	)
}
