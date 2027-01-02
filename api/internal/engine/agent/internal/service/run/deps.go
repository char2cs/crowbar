package run

import (
	"context"

	ledgerprompt "github.com/char2cs/crowbar/api/internal/domain/ledger/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/compaction"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/interrupt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/shell"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swaplaunch/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/unviewed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	promptanswer "github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/retractor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termanswer"
)

type Deps struct {
	Prompt interface {
		SendOrQueue(ctx context.Context, threadID, text, requestID, providerID string, chosen *selection.Chat) (submission.Submission, error)
		ReleaseQueue(ctx context.Context, threadID string) error
		Retract(ctx context.Context, threadID, requestID, takeBack string) (retractor.Result, error)
		Unqueue(ctx context.Context, threadID, requestID, takeBack string) (retractor.Result, error)
		Outcomes(ctx context.Context, threadID string, requestIDs []string) (map[string]ledgerprompt.Outcome, error)
	}
	Answer     promptanswer.Responder
	WaitAnswer termanswer.Answerer
	Stop       halt.Thread
	Kill       interrupt.KillThread
	ShellStop  shell.Stopper
	Resume     resume.Chat
	Switching  provider.Provider
	Compact    compaction.Compaction
	Unviewed   unviewed.Unviewing
	Ingest     interface {
		ArmManualCompaction(chatID string)
	}
}
