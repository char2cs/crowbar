package refuse

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrBadPackage = problem.New(problem.InvalidArgument, "bad package")

type BadPackage struct {
	Key    string
	Reason string
}

func (e BadPackage) Error() string {
	return ErrBadPackage.Error() + ": " + e.Key + ": " + e.Reason
}

func (e BadPackage) Detail() string {
	return fmt.Sprintf("This is a bad package and was not installed. %s: %s.", e.Key, e.Reason)
}

func (e BadPackage) Unwrap() error { return ErrBadPackage }
