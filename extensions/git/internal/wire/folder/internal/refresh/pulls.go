package refresh

import "github.com/char2cs/crowbar/extensions/git/internal/forge"

type Pulls interface {
	PollOnView(
		cwd string,
		branch string,
	) (
		state forge.State,
		err error,
	)
}
