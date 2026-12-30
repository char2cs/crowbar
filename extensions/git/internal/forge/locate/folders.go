package locate

import "github.com/char2cs/crowbar/extensions/git/internal/folder/store"

type Folders interface {
	List(space string) (
		entries []store.Entry,
		err error,
	)
}
