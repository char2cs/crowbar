package probe

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/hook"
)

type hookListener struct {
	url  hook.URL
	home string
}

func (h hookListener) URL() (
	string,
	error,
) {
	return h.url.Read(h.home)
}
