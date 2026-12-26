package review

import (
	port "github.com/char2cs/crowbar/extensions/git/internal/review/port"
)

func NewDeps(ports Ports) port.Deps {
	return port.Deps{
		Reader:  ports.Reader,
		Writer:  ports.Writer,
		Events:  ports.Events,
		Calls:   ports.Calls,
		Avatars: ports.Avatars,
		Clock:   ports.Clock,
		Files:   ports.Files,
		Minter:  minter{names: ports.Names},
	}
}
