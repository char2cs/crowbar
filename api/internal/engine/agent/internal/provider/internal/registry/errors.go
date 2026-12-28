package registry

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrBlocked = problem.New(problem.Unprocessable, "agent: descriptor has errors")
	ErrExists  = problem.New(problem.InvalidArgument, "agent: provider already exists")
	ErrMissing = problem.New(problem.NotFound, "There is no agent with this id.")
	ErrShipped = problem.New(problem.Forbidden, "This agent comes with Crowbar. It can be turned off, not removed.")
	ErrInUse   = problem.New(problem.Conflict, "This agent has running chats. Stop them, then remove it.")
)
