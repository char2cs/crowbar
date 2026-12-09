package transcript

import "github.com/char2cs/crowbar/api/internal/domain/problem"

func IsNotFound(err error) bool {
	return problem.CodeOf(err) == problem.NotFound
}
