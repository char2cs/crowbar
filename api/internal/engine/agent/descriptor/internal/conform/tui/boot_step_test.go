package tui_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/providerport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/tui"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"
)

type fakeHost struct {
	script     string
	resume     string
	options    live.Options
	records    []live.HookRecord
	turnEnded  bool
	parseErr   error
	refused    bool
	descriptor spec.Descriptor
}

func scripted(script string) fakeHost {
	return fakeHost{script: script, options: live.Options{BootWindow: time.Second, ResumeWindow: time.Second, TurnTimeout: 2 * time.Second}}
}

func (h fakeHost) Options() live.Options          { return h.options }
func (h fakeHost) Descriptor() *spec.Descriptor   { return &h.descriptor }
func (h fakeHost) HookRecords() []live.HookRecord { return h.records }
func (h fakeHost) HasHook(string) bool            { return h.turnEnded }
func (h fakeHost) TmpDir(string) (
	string,
	error,
) {
	return "", nil
}

func (h fakeHost) Runtime() providerport.Runtime {
	return providerport.Runtime{Screens: h, Hooks: h, Resumes: h}
}

func (h fakeHost) Spawn(
	ctx context.Context,
	_ string,
	_ []inject.Step,
) (
	*process.Term,
	error,
) {
	if h.script == "" {
		return nil, errors.New("nothing to spawn")
	}
	return process.StartTerm(ctx, []string{"/bin/sh", "-c", h.script}, nil, "")
}

func (h fakeHost) MatchTerminalPrompt(screen string) (
	provider.TerminalPrompt,
	bool,
) {
	return provider.TerminalPrompt{Kind: "workspace_trust"}, strings.Contains(screen, "trust this folder")
}

func (h fakeHost) ParseHook(
	string,
	[]byte,
) error {
	return h.parseErr
}

func (h fakeHost) ParseTelemetry(
	[]byte,
	time.Time,
) error {
	return h.parseErr
}

func (h fakeHost) ResumeArg() (
	string,
	bool,
) {
	return h.resume, h.resume != ""
}

func (h fakeHost) RefusedResume(
	int,
	string,
) (
	string,
	bool,
) {
	return "no such session", h.refused
}

func statuses(outcomes []step.Outcome) (byName map[string]step.Status) {
	byName = map[string]step.Status{}
	for _, outcome := range outcomes {
		byName[outcome.Name] = outcome.Status
	}
	return byName
}

func TestBoot(t *testing.T) {
	cases := []struct {
		name   string
		script string
		want   step.Status
	}{
		{"cannot spawn", "", step.StatusFail},
		{"dies at boot", "exit 3", step.StatusFail},
		{"parks on a trust prompt", "echo trust this folder; read line", step.StatusWarn},
		{"stays up", "read line", step.StatusPass},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := statuses(tui.Boot(t.Context(), scripted(tc.script)))

			assert.Equal(t, tc.want, got["tui_boot"])
		})
	}
}
