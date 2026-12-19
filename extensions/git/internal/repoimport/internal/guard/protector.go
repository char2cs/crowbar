package guard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
)

type Protector interface {
	Provision(
		space locale.Space,
		top string,
	) error
}
