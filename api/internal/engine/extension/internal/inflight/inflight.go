package inflight

import "github.com/char2cs/crowbar/api/internal/domain/extension"

type Inflight interface {
	Enter(
		id extension.ID,
	) error

	Leave(
		id extension.ID,
	) error

	MarkClean() error
}
