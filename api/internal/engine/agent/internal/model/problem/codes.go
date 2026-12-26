package problem

import "github.com/char2cs/crowbar/api/internal/domain/problem"

const (
	InvalidArgument         = problem.InvalidArgument
	NotFound                = problem.NotFound
	Conflict                = problem.Conflict
	BadGateway              = problem.BadGateway
	FailedDependency        = problem.FailedDependency
	ChatBusy                = problem.ChatBusy
	SessionLost             = problem.SessionLost
	LiveTUIRequired         = problem.LiveTUIRequired
	PromptSubmitUnsupported = problem.PromptSubmitUnsupported
	PromptWithProvider      = problem.PromptWithProvider
	RequestIDConflict       = problem.RequestIDConflict
	RequestOutcomeUncertain = problem.RequestOutcomeUncertain
	AgentNotStarted         = problem.AgentNotStarted
)
