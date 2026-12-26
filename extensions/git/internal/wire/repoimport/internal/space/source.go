package space

import (
	hostspace "github.com/char2cs/crowbar/extensions/git/internal/host/space"
)

type Source interface {
	Get(id string) (
		space hostspace.Space,
		err error,
	)
	List() []hostspace.Space
}
