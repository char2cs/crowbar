package scope

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrOutOfScope = problem.New(problem.Forbidden, "that chat is outside the folders this chat can see")
	ErrOwnThread  = problem.New(
		problem.Forbidden,
		"that chat is a thread of this one; a chat reads the chats ABOVE it, never below",
	)
)
