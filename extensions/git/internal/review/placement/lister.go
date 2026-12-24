package placement

import "github.com/char2cs/crowbar/extensions/git/internal/review/discussion"

type Lister interface {
	List(
		owner string,
		withResolved bool,
	) (
		threads []discussion.Thread,
		err error,
	)
}
