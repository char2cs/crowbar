package permission

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type approveBody struct {
	Extension string `json:"extension"`
	Grant     string `json:"grant"`
}

type failure string

const (
	errApproveBody  = failure("approve body must be {extension, grant}")
	errUnknownGrant = failure("unknown grant")
)

func (f failure) Error() (message string) {
	return string(f)
}

func (f failure) Unwrap() (err error) {
	return problem.New(problem.InvalidArgument, string(f))
}
