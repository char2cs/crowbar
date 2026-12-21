package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termanswer"

	promptanswer "github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/compaction"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/interrupt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/resume"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/shell"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swaplaunch/provider"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/unviewed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/intake"
)

type Runs struct {
	prompt     *prompt.Prompt
	answer     promptanswer.Responder
	waitAnswer termanswer.Answerer
	stop       halt.StopThread
	kill       interrupt.KillThread
	shellstop  shell.Stopper
	resume     resume.Chat
	switching  provider.SwitchProvider
	compact    compaction.Compaction
	unviewed   unviewed.Unviewing
	ingest     intake.Committing
}

func newRuns(
	stage *stages,
) *Runs {
	return &Runs{
		prompt:     stage.prompt.prompt,
		answer:     stage.prompt.answer,
		waitAnswer: stage.prompt.termwaitAnswer,
		stop:       stage.stop.thread,
		kill:       stage.stop.kill,
		shellstop:  stage.compact.shellstop,
		resume:     stage.switching.resume,
		switching:  stage.switching.provider,
		compact:    stage.compact.compact,
		unviewed:   stage.unviewed,
		ingest:     stage.ingest.committing,
	}
}

func (r *Runs) Send(
	ctx context.Context,
	threadID string,
	text string,
	requestID string,
	provider string,
	selection *ChatSelection,
) (
	PromptSubmission,
	error,
) {
	return r.prompt.SendWithSwitch(ctx, threadID, text, requestID, provider, selection)
}

func (r *Runs) Retract(
	ctx context.Context,
	threadID string,
	requestID string,
) (
	RetractResult,
	error,
) {
	return r.prompt.Retract(ctx, threadID, requestID)
}

func (r *Runs) Answer(
	ctx context.Context,
	threadID string,
	choiceID string,
	optionIDs []string,
	reason string,
	content []byte,
) error {
	return r.answer.Answer(ctx, threadID, choiceID, optionIDs, reason, content)
}

func (r *Runs) AnswerTerminalWait(
	ctx context.Context,
	threadID string,
	answerID string,
) error {
	return r.waitAnswer.Answer(ctx, threadID, answerID)
}

func (r *Runs) Stop(
	ctx context.Context,
	threadID string,
) error {
	return r.stop.Stop(ctx, threadID)
}

func (r *Runs) Kill(
	ctx context.Context,
	threadID string,
) error {
	return r.kill.Kill(ctx, threadID)
}

func (r *Runs) StopShell(
	ctx context.Context,
	threadID string,
	shellID string,
) error {
	return r.shellstop.Stop(ctx, threadID, shellID)
}

func (r *Runs) Resume(
	ctx context.Context,
	threadID string,
) (
	string,
	error,
) {
	return r.resume.Resume(ctx, threadID)
}

func (r *Runs) Switch(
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

func (r *Runs) Compact(
	ctx context.Context,
	threadID string,
) error {
	r.ingest.ArmManualCompaction(threadID)
	return r.compact.Compact(ctx, threadID)
}

func (r *Runs) Viewed(
	threadID string,
) {
	r.unviewed.Viewed(threadID)
}

func (r *Runs) Unviewed(
	ctx context.Context,
	threadID string,
) {
	r.unviewed.Unviewed(ctx, threadID)
}
