package conform

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

const (
	stepResumeUnknown = "resume_unknown"
	unknownSessionID  = "00000000-0000-4000-8000-00000000c0de"
	positionalKey     = "positional"
	resumeTail        = 160
	parkedBeforeAsk   = "(first-run setup, login or folder trust); log the CLI in once, or rerun with --cwd set to a directory it trusts"
)

func (l *live) resumeUnknown(ctx context.Context) Step {
	arg, declared := l.runtime.Resumes.ResumeArg()
	if !declared {
		return skip(stepResumeUnknown, "the descriptor declares no session.resume")
	}
	tmp, err := l.tmpDir("resume")
	if err != nil {
		return fail(stepResumeUnknown, err.Error())
	}
	terminal, err := l.spawn(ctx, tmp, resumeSteps(arg))
	if err != nil {
		return fail(stepResumeUnknown, err.Error())
	}
	defer terminal.close()
	return l.awaitRefusal(terminal)
}

func resumeSteps(arg string) (steps []spec.InjectStep) {
	expanded := template.Values{ID: unknownSessionID}.Replacer().Replace(arg)
	for _, part := range strings.Fields(expanded) {
		steps = append(steps, spec.InjectStep{Verb: verbPassArg, Args: map[string]any{positionalKey: part}})
	}
	return steps
}

func (l *live) awaitRefusal(terminal *term) Step {
	deadline := time.Now().Add(l.opts.ResumeWindow)
	for time.Now().Before(deadline) {
		if ended, code := terminal.exited(pollEvery); ended {
			return l.refusalStep(code, terminal.text())
		}
		if prompt, matched := l.runtime.Screens.MatchTerminalPrompt(terminal.text()); matched {
			return warn(stepResumeUnknown, fmt.Sprintf("parked on a %s prompt before resuming %s", promptName(prompt.Kind), parkedBeforeAsk))
		}
	}
	return fail(stepResumeUnknown, fmt.Sprintf(
		"still running after %s on an unknown session; a lost session would look live: %s",
		l.opts.ResumeWindow, tail(terminal.text(), resumeTail),
	))
}

func (l *live) refusalStep(
	code int,
	screen string,
) Step {
	if l.descriptor.Session.Refused == nil {
		return warn(stepResumeUnknown, fmt.Sprintf(
			"exited %d; declare session.refused so a chat can tell a refused resume from a crash", code,
		))
	}
	if line, refused := l.runtime.Resumes.RefusedResume(code, screen); refused {
		return pass(stepResumeUnknown, fmt.Sprintf("exited %d refusing an unknown session: %s", code, line))
	}
	return fail(stepResumeUnknown, fmt.Sprintf(
		"exited %d, which session.refused does not recognise; a lost session would never be noticed: %s",
		code, tail(screen, resumeTail),
	))
}
