package admission

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func NotFound(err error) bool {
	return problem.CodeOf(err) == problem.NotFound
}
