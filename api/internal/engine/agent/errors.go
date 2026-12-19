package agent

import (
	"fmt"

	answerrefusal "github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer/refusal"
	promptrefusal "github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/refusal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

var (
	ErrUnauthorized      = fmt.Errorf("agent: token not accepted: %w", problem.ErrUnauthorized)
	ErrServerNotInjected = fmt.Errorf("agent: server not injected for this token: %w", problem.ErrNotFound)
	ErrUnknownRunner     = transcript.ErrUnknownRunner
	ErrBusy              = promptrefusal.ErrBusy
	ErrMoving            = promptrefusal.ErrMoving
	ErrWithProvider      = promptrefusal.ErrWithProvider
	ErrSessionLost       = promptrefusal.ErrSessionLost
	ErrRequestIDInUse    = promptrefusal.ErrRequestIDConflict
	ErrNotWaiting        = answerrefusal.ErrNotWaiting
	ErrNotPending        = answerrefusal.ErrNotPending
	ErrNoPromptWaiting   = termwait.ErrNoPromptWaiting
	ErrNoSuchAnswer      = termwait.ErrNoSuchAnswer
	ErrProviderGone      = termwait.ErrProviderGone
	ErrSessionNotLive    = promptrefusal.ErrSessionUnavailable
	ErrSubmitUnsupported = promptrefusal.ErrUnsupported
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
