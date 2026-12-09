package discovery

import "errors"

var (
	ErrUnsupported     = errors.New("agents: provider declares no model discovery")
	ErrInvalidWorkdir  = errors.New("agents: model discovery worktree is invalid")
	ErrMalformedOutput = errors.New("agents: model discovery output is malformed")
)
