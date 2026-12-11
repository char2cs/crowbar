package structure

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type SpaceTask struct {
	Operation domainoperation.Operation
	Key       domain.IdempotencyKey
	Consent   domainoperation.DeleteConsent
}
