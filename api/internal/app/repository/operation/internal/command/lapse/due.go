package lapse

import (
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type LeaseDue func(op domainoperation.Operation) bool
