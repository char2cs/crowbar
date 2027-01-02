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

type running struct {
	prompt interface {
		SendOrQueue(ctx context.Context, threadID, text, requestID, providerID string, chosen *selection.Chat) (submission.Submission, error)
		ReleaseQueue(ctx context.Context, threadID string) error
		Retract(ctx context.Context, threadID, requestID, takeBack string) (retractor.Result, error)
		Unqueue(ctx context.Context, threadID, requestID, takeBack string) (retractor.Result, error)
		Outcomes(ctx context.Context, threadID string, requestIDs []string) (map[string]ledgerprompt.Outcome, error)
	}
	answer     promptanswer.Responder
	waitAnswer termanswer.Answerer
	stop       halt.Thread
	kill       interrupt.KillThread
	shellstop  shell.Stopper
	resume     resume.Chat
	switching  provider.Provider
	compact    compaction.Compaction
	unviewed   unviewed.Unviewing
	ingest     interface {
		ArmManualCompaction(chatID string)
	}
}

func (r running) Send(
	ctx context.Context,
	threadID string,
	text string,
	requestID string,
	providerID string,
	chosen *selection.Chat,
) (
	submission.Submission,
	error,
) {
	return r.prompt.SendOrQueue(ctx, threadID, text, requestID, providerID, chosen)
}

func (r running) ReleaseQueue(
	ctx context.Context,
	threadID string,
) error {
	return r.prompt.ReleaseQueue(ctx, threadID)
}

func (r running) Retract(
	ctx context.Context,
	threadID string,
	requestID string,
	takeBack string,
) (
	retractor.Result,
	error,
) {
	return r.prompt.Retract(ctx, threadID, requestID, takeBack)
}

func (r running) Unqueue(
	ctx context.Context,
	threadID string,
	requestID string,
	takeBack string,
) (
	retractor.Result,
	error,
) {
	return r.prompt.Unqueue(ctx, threadID, requestID, takeBack)
}

func (r running) Outcomes(
	ctx context.Context,
	threadID string,
	requestIDs []string,
) (
	map[string]ledgerprompt.Outcome,
	error,
) {
	return r.prompt.Outcomes(ctx, threadID, requestIDs)
}

func (r running) Answer(
	ctx context.Context,
	threadID string,
	choiceID string,
	optionIDs []string,
	reason string,
	content []byte,
) error {
	return r.answer.Answer(ctx, threadID, choiceID, optionIDs, reason, content)
}

func (r running) AnswerTerminalWait(
	ctx context.Context,
	threadID string,
	answerID string,
) error {
	return r.waitAnswer.Answer(ctx, threadID, answerID)
}

func (r running) Stop(
	ctx context.Context,
	threadID string,
) error {
	return r.stop.Stop(ctx, threadID)
}

func (r running) Kill(
	ctx context.Context,
	threadID string,
) error {
	return r.kill.Kill(ctx, threadID)
}

func (r running) StopShell(
	ctx context.Context,
	threadID string,
	shellID string,
) error {
	return r.shellstop.Stop(ctx, threadID, shellID)
}

func (r running) Resume(
	ctx context.Context,
	threadID string,
) (
	string,
	error,
) {
	return r.resume.Resume(ctx, threadID)
}

func (r running) Switch(
	ctx context.Context,
	threadID string,
	providerID string,
	surface string,
) (
	string,
	error,
) {
	return r.switching.Switch(ctx, threadID, providerID, surface)
}

func (r running) Compact(
	ctx context.Context,
	threadID string,
) error {
	r.ingest.ArmManualCompaction(threadID)
	return r.compact.Compact(ctx, threadID)
}

func (r running) Viewed(
	threadID string,
) {
	r.unviewed.Viewed(threadID)
}

func (r running) Unviewed(
	ctx context.Context,
	threadID string,
) {
	r.unviewed.Unviewed(ctx, threadID)
}
