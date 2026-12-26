package testutil

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func CodeOf(err error) problem.Code {
	if err == nil {
		return ""
	}
	return problem.CodeOf(err)
}
