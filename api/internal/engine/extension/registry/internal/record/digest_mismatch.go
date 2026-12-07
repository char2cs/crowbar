package record

import "github.com/char2cs/crowbar/api/internal/domain/problem"

const ExitDigestMismatch = 18

var ErrDigestMismatch = problem.New(problem.Conflict, "a different package with this version is installed")

type DigestMismatch struct {
	Version Version
}

func (e DigestMismatch) Error() string {
	return ErrDigestMismatch.Error() + ": " + e.Version.String()
}

func (e DigestMismatch) Unwrap() error { return ErrDigestMismatch }

func (e DigestMismatch) Exit() int { return ExitDigestMismatch }
