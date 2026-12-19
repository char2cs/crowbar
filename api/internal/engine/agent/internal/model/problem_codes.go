package model

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	ProblemNotFound                = problem.NotFound
	ProblemConflict                = problem.Conflict
	ProblemBadGateway              = problem.BadGateway
	ProblemFailedDependency        = problem.FailedDependency
	ProblemChatBusy                = problem.ChatBusy
	ProblemSessionLost             = problem.SessionLost
	ProblemLiveTUIRequired         = problem.LiveTUIRequired
	ProblemPromptSubmitUnsupported = problem.PromptSubmitUnsupported
	ProblemPromptWithProvider      = problem.PromptWithProvider
	ProblemRequestIDConflict       = problem.RequestIDConflict
	ProblemRequestOutcomeUncertain = problem.RequestOutcomeUncertain
)
