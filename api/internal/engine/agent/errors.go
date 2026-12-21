package agent

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termanswer"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
)

var (
	ErrUnauthorized      = fmt.Errorf("agent: token not accepted: %w", problem.ErrUnauthorized)
	ErrServerNotInjected = fmt.Errorf("agent: server not injected for this token: %w", problem.ErrNotFound)
	ErrUnknownRunner     = deadletter.ErrUnknownRunner
	ErrBusy              = submission.ErrBusy
	ErrMoving            = submission.ErrMoving
	ErrWithProvider      = submission.ErrWithProvider
	ErrSessionLost       = submission.ErrSessionLost
	ErrRequestIDInUse    = submission.ErrRequestIDConflict
	ErrNotWaiting        = answer.ErrNotWaiting
	ErrNotPending        = answer.ErrNotPending
	ErrNoPromptWaiting   = termanswer.ErrNoPromptWaiting
	ErrNoSuchAnswer      = termanswer.ErrNoSuchAnswer
	ErrProviderGone      = termanswer.ErrProviderGone
	ErrSessionNotLive    = submission.ErrSessionUnavailable
	ErrSubmitUnsupported = submission.ErrUnsupported
)

var (
	ErrSlashUnsupported   = problem.New(problem.CatalogUnsupported, "agent: provider does not support deterministic slash catalog discovery")
	ErrSlashTimeout       = problem.New(problem.CatalogTimeout, "agent: slash catalog discovery timed out")
	ErrSlashUnavailable   = problem.New(problem.CatalogCommandUnavailable, "agent: provider command for slash catalog discovery is unavailable")
	ErrSlashOutputLimit   = problem.New(problem.CatalogOutputLimit, "agent: slash catalog command exceeded its safe output limit")
	ErrSlashCommandFailed = problem.New(problem.CatalogCommandFailed, "agent: slash catalog provider command failed")
	ErrSlashMalformed     = problem.New(problem.CatalogMalformedOutput, "agent: slash catalog provider output was malformed")
	ErrSlashSuperseded    = problem.New(problem.CatalogSuperseded, "agent: slash catalog request was superseded by a newer request")
)
