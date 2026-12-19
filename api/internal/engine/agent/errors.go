package agent

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
)

var (
	ErrUnauthorized      = fmt.Errorf("agent: token not accepted: %w", problem.ErrUnauthorized)
	ErrServerNotInjected = fmt.Errorf("agent: server not injected for this token: %w", problem.ErrNotFound)
	ErrUnknownRunner     = deadletter.ErrUnknownRunner
	ErrBusy              = prompt.ErrBusy
	ErrMoving            = prompt.ErrMoving
	ErrWithProvider      = prompt.ErrWithProvider
	ErrSessionLost       = prompt.ErrSessionLost
	ErrRequestIDInUse    = prompt.ErrRequestIDConflict
	ErrNotWaiting        = prompt.ErrNotWaiting
	ErrNotPending        = prompt.ErrNotPending
	ErrNoPromptWaiting   = prompt.ErrNoPromptWaiting
	ErrNoSuchAnswer      = prompt.ErrNoSuchAnswer
	ErrProviderGone      = prompt.ErrProviderGone
	ErrSessionNotLive    = prompt.ErrSessionUnavailable
	ErrSubmitUnsupported = prompt.ErrUnsupported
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
