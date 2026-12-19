package notfound

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func Is(err error) bool {
	return problem.CodeOf(err) == problem.NotFound
}
