package agent

import (
	providers "github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/runner"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termanswer"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/deadletter"
)

var (
	ErrUnauthorized      = runner.ErrUnauthorized
	ErrServerNotInjected = runner.ErrServerNotInjected
	ErrUnknownRunner     = deadletter.ErrUnknownRunner
	ErrBusy              = submission.ErrBusy
	ErrMoving            = submission.ErrMoving
	ErrMoveTargetBusy    = record.ErrMoveTargetBusy
	ErrMoveTargetGone    = record.ErrMoveTargetGone
	ErrWithProvider      = submission.ErrWithProvider
	ErrSessionLost       = submission.ErrSessionLost
	ErrRequestIDInUse    = submission.ErrRequestIDConflict
	ErrNotWaiting        = answer.ErrNotWaiting
	ErrNotPending        = answer.ErrNotPending
	ErrThreadStarted     = record.ErrStarted
	ErrNoPromptWaiting   = termanswer.ErrNoPromptWaiting
	ErrNoSuchAnswer      = termanswer.ErrNoSuchAnswer
	ErrProviderGone      = termanswer.ErrProviderGone
	ErrSessionNotLive    = submission.ErrSessionUnavailable
	ErrSubmitUnsupported = submission.ErrUnsupported
)

var (
	ErrSlashUnsupported   = providers.ErrSlashUnsupported
	ErrSlashTimeout       = providers.ErrSlashTimeout
	ErrSlashUnavailable   = providers.ErrSlashUnavailable
	ErrSlashOutputLimit   = providers.ErrSlashOutputLimit
	ErrSlashCommandFailed = providers.ErrSlashCommandFailed
	ErrSlashMalformed     = providers.ErrSlashMalformed
	ErrSlashSuperseded    = providers.ErrSlashSuperseded
)
