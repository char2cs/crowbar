package placement

import "github.com/char2cs/crowbar/extensions/git/internal/review/discussion"

type Store interface {
	List(owner string) (
		threads []discussion.Thread,
		err error,
	)
}
