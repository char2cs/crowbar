package constraintport

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type ConstraintsDeclared interface {
	Constrains(
		owner extension.ID,
		op string,
	) bool
}
