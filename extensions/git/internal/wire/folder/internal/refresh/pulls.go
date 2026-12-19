package refresh

import (
	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
)

type Pulls interface {
	PollOnView(
		cwd string,
		branch string,
	) (
		state pull.State,
		err error,
	)
}
