package post

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
)

type Post struct {
	deps port.Deps
}

func New(deps port.Deps) *Post {
	return &Post{deps: deps}
}
