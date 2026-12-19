package reconcile

import (
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type bootRefusal struct {
	op    domainoperation.Operation
	cause error
}
