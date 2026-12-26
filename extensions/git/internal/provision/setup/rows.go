package setup

import "github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"

type Rows interface {
	OwnerAt(
		space string,
		key string,
	) (
		owner lineage.Owner,
		found bool,
		err error,
	)
}
