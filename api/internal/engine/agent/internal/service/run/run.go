package run

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/retractor"
)

type Run interface {
	Send(
		ctx context.Context,
		threadID string,
		text string,
		requestID string,
		providerID string,
		selection *selection.Chat,
	) (
		submission.Submission,
		error,
	)
	Retract(
		ctx context.Context,
		threadID string,
		requestID string,
	) (
		retractor.Result,
		error,
	)
	Answer(
		ctx context.Context,
		threadID string,
		choiceID string,
		optionIDs []string,
		reason string,
		content []byte,
	) error
	AnswerTerminalWait(
		ctx context.Context,
		threadID string,
		answerID string,
	) error
	Stop(
		ctx context.Context,
		threadID string,
	) error
	Kill(
		ctx context.Context,
		threadID string,
	) error
	StopShell(
		ctx context.Context,
		threadID string,
		shellID string,
	) error
	Resume(
		ctx context.Context,
		threadID string,
	) (
		string,
		error,
	)
	Switch(
		ctx context.Context,
		threadID string,
		providerID string,
		surface string,
	) (
		string,
		error,
	)
	Compact(
		ctx context.Context,
		threadID string,
	) error
	Viewed(
		threadID string,
	)
	Unviewed(
		ctx context.Context,
		threadID string,
	)
}

func New(
	deps Deps,
) Run {
	return running{
		prompt:     deps.Prompt,
		answer:     deps.Answer,
		waitAnswer: deps.WaitAnswer,
		stop:       deps.Stop,
		kill:       deps.Kill,
		shellstop:  deps.ShellStop,
		resume:     deps.Resume,
		switching:  deps.Switching,
		compact:    deps.Compact,
		unviewed:   deps.Unviewed,
		ingest:     deps.Ingest,
	}
}
