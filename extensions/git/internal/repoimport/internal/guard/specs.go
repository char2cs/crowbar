package guard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/locale"
)

type Specs interface {
	Spec(
		space locale.Space,
		top string,
		branch string,
	) (
		spec record.Spec,
		kind scope.Kind,
		err error,
	)
}
