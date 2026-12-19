package guard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
)

type Specs interface {
	Spec(
		space locale.Space,
		top string,
		branch string,
	) (
		spec record.Spec,
		kind lock.Kind,
		err error,
	)
}
