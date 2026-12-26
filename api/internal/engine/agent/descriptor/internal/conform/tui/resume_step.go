package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/template"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
	modeltemplate "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

const (
	stepResumeUnknown = "resume_unknown"
	unknownSessionID  = "00000000-0000-4000-8000-00000000c0de"
	positionalKey     = "positional"
	resumeTail        = 160
	parkedBeforeAsk   = "(first-run setup, login or folder trust); log the CLI in once, or rerun with --cwd set to a directory it trusts"
)

func ResumeUnknown(
	ctx context.Context,
	l Host,
) step.Outcome {
	arg, declared := l.Runtime().Resumes.ResumeArg()
	if !declared {
		return step.Skip(stepResumeUnknown, "the descriptor declares no session.resume")
	}
	tmp, err := l.TmpDir("resume")
	if err != nil {
		return step.Fail(stepResumeUnknown, err.Error())
	}
	terminal, err := l.Spawn(ctx, tmp, resumeSteps(arg))
	if err != nil {
		return step.Fail(stepResumeUnknown, err.Error())
	}
	defer terminal.Close()
	return awaitRefusal(l, terminal)
}

func resumeSteps(arg string) (steps []inject.Step) {
	expanded := modeltemplate.Values{ID: unknownSessionID}.Replacer().Replace(arg)
	for _, part := range strings.Fields(expanded) {
		steps = append(steps, inject.Step{Verb: template.VerbPassArg, Args: map[string]any{positionalKey: part}})
	}
	return steps
}

func awaitRefusal(
	l Host,
	terminal *process.Term,
) step.Outcome {
	deadline := time.Now().Add(l.Options().ResumeWindow)
	for time.Now().Before(deadline) {
		if ended, code := terminal.Exited(pollEvery); ended {
			return refusalStep(l, code, terminal.Text())
		}
		if prompt, matched := l.Runtime().Screens.MatchTerminalPrompt(terminal.Text()); matched {
			return step.Warn(stepResumeUnknown, fmt.Sprintf("parked on a %s prompt before resuming %s", promptName(prompt.Kind), parkedBeforeAsk))
		}
	}
	return step.Fail(stepResumeUnknown, fmt.Sprintf(
		"still running after %s on an unknown session; a lost session would look live: %s",
		l.Options().ResumeWindow, process.Tail(terminal.Text(), resumeTail),
	))
}

func refusalStep(
	l Host,
	code int,
	screen string,
) step.Outcome {
	if l.Descriptor().Session.Refused == nil {
		return step.Warn(stepResumeUnknown, fmt.Sprintf(
			"exited %d; declare session.refused so a chat can tell a refused resume from a crash", code,
		))
	}
	if line, refused := l.Runtime().Resumes.RefusedResume(code, screen); refused {
		return step.Pass(stepResumeUnknown, fmt.Sprintf("exited %d refusing an unknown session: %s", code, line))
	}
	return step.Fail(stepResumeUnknown, fmt.Sprintf(
		"exited %d, which session.refused does not recognise; a lost session would never be noticed: %s",
		code, process.Tail(screen, resumeTail),
	))
}
