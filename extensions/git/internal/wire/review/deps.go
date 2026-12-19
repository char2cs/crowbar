package review

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

func NewDeps(ports Ports) review.Deps {
	return review.Deps{
		Reader:  ports.Reader,
		Writer:  ports.Writer,
		Events:  ports.Events,
		Calls:   ports.Calls,
		Avatars: ports.Avatars,
		Clock:   ports.Clock,
		Minter:  minter{names: ports.Names},
	}
}
