package ext

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Statuses interface {
	Status(
		id extension.ID,
	) (
		Status,
		error,
	)
}
