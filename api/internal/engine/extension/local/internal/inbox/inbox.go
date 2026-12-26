package inbox

import (
	"context"
)

type Inbox interface {
	Pending(
		ctx context.Context,
	) (
		entries []Entry,
		err error,
	)
	Folder() (
		dir string,
		err error,
	)
	Discard(
		path string,
	) error
	Quarantine(
		path string,
	) error
}
