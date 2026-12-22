package newthread

import (
	creationport "github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/creation/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/failure"
	launchport "github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/launch/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrial/lookup"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrial/step"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrieval"
	submissionport "github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/submission/port"
)

type (
	CreateRequest    = request.Request
	CreateFooter     = request.Footer
	CreateSettler    = creationport.CreateSettler
	CreateStarter    = creationport.CreateStarter
	FailOperations   = failure.Operations
	PullFooters      = retrieval.Footers
	RetryAttempts    = lookup.RetryAttempts
	RetryExtensions  = lookup.RetryExtensions
	RetryIntents     = lookup.RetryIntents
	RetryReader      = lookup.RetryReader
	RetryProgress    = step.RetryProgress
	StartProgress    = launchport.StartProgress
	StartReader      = launchport.StartReader
	StartSettler     = launchport.StartSettler
	SubmitExtensions = submissionport.SubmitExtensions
	SubmitIntents    = submissionport.SubmitIntents
	SubmitProgress   = submissionport.SubmitProgress
)
