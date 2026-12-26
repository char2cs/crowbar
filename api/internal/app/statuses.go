package app

import "github.com/char2cs/crowbar/api/internal/domain/extension"

type Statuses interface {
	Status(
		id extension.ID,
	) (
		extension.Status,
		error,
	)
}
