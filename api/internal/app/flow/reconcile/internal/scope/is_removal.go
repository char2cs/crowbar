package scope

import domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"

func IsRemoval(
	op domainoperation.Operation,
) bool {
	return op.Action != nil && op.Kind != domainoperation.ThreadCreate
}
