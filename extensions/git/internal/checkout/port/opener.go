package port

import "github.com/char2cs/crowbar/extensions/git/internal/forge/locate"

type Opener func(repository locate.Repository) (
	inspector Inspector,
	err error,
)
