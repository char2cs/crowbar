package starting

import "github.com/char2cs/crowbar/api/internal/domain/problem"

var (
	ErrNotOwned   = problem.New(problem.Forbidden, "only chats this extension started")
	ErrNoProvider = problem.New(problem.FailedDependency, "No agent is set up to start a chat with.")
)
