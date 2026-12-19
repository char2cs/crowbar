package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type hookListener struct {
	url  port.HookURL
	home string
}

func (h hookListener) URL() (
	string,
	error,
) {
	return h.url.Read(h.home)
}
