package claim

import "github.com/char2cs/crowbar/api/internal/domain/problem"

var ErrCancelled = problem.New(problem.Conflict, "agent: this key was cancelled, so it starts no chat")
