package site

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
)

type Folder struct {
	ID    string
	Owner string
	Kind  scope.Kind
}
