package command

import (
	"time"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Change func(
	op domainoperation.Operation,
	now time.Time,
) (
	domainoperation.Operation,
	error,
)
