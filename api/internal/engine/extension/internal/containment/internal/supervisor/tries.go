package supervisor

import "github.com/char2cs/crowbar/api/internal/domain/extension"

type Tries interface {
	Tried(
		id extension.ID,
		job string,
		reason string,
	) (
		dropped bool,
	)
	Forget(
		id extension.ID,
		job string,
	)
}
