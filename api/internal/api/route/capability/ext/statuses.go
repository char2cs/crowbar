package ext

import "github.com/char2cs/crowbar/api/internal/domain"

type Statuses interface {
	Status(
		id domain.ExtensionID,
	) (
		Status,
		error,
	)
}
