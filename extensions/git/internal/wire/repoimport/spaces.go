package repoimport

import hostspace "github.com/char2cs/crowbar/extensions/git/internal/host/space"

type Spaces interface {
	Get(id string) (
		space hostspace.Space,
		err error,
	)
	List() []hostspace.Space
}
