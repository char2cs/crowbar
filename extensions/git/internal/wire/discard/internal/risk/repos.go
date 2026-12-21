package risk

import (
	port "github.com/char2cs/crowbar/extensions/git/internal/discard/port"
)

type repos struct {
	Defaults Defaults
}

func (r repos) DefaultBranch(root string) (
	branch string,
	err error,
) {
	return r.Defaults.DefaultBranch(root), nil
}

func New(
	defaults Defaults,
) port.Repos {
	return repos{
		Defaults: defaults,
	}
}
