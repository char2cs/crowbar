package guard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
)

type Specs interface {
	Spec(
		space locale.Space,
		top string,
		branch string,
	) (
		spec folder.Spec,
		kind scope.Kind,
		err error,
	)
}
