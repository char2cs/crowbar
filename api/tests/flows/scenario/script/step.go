package script

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/inspect"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

var (
	ErrNonPositiveAdvance = errors.New("scenario: clock.advance needs a positive duration")
	ErrSurfaceMismatch    = errors.New("scenario: step surface does not match the step's member")
	ErrReservedCapture    = errors.New("scenario: capture name is reserved")
)

type Step struct {
	ID           string              `yaml:"id"`
	Surface      kind.Surface        `yaml:"surface"`
	Host         string              `yaml:"host"`
	OnlyIn       []condition.Variant `yaml:"only-in"`
	As           StepAs              `yaml:"as"`
	Capture      map[string]string   `yaml:"capture"`
	Key          string              `yaml:"key"`
	Type         string              `yaml:"type"`
	Click        *gesture.Click      `yaml:"click"`
	RightClick   string              `yaml:"right-click"`
	Drag         *gesture.StepDrag   `yaml:"drag"`
	Menu         *gesture.StepMenu   `yaml:"menu"`
	Paste        *gesture.StepPaste  `yaml:"paste"`
	Post         *invoke.Call        `yaml:"post"`
	Get          *invoke.Call        `yaml:"get"`
	GetUntil     *invoke.GetUntil    `yaml:"get-until"`
	CLI          *invoke.CLICall     `yaml:"cli"`
	WaitFor      *invoke.WaitFor     `yaml:"wait-for"`
	ClockAdvance *time.Duration      `yaml:"clock.advance"`
	Fault        *condition.Fault    `yaml:"fault"`
	PaneQuery    *inspect.PaneQuery  `yaml:"pane.query"`
	PaneEval     *inspect.PaneEval   `yaml:"pane.eval"`
	PaneCheck    *inspect.PaneCheck  `yaml:"pane.check"`
	ShellWait    *gesture.ShellWait  `yaml:"shell-wait"`
	Relaunch     bool                `yaml:"relaunch"`

	Versions map[daemon.APIVersion]StepVersion `yaml:"versions"`
}

func (s Step) Validate(declared []kind.Surface) error {
	if err := s.validateModifiers(); err != nil {
		return err
	}
	allowed := declared
	if s.Surface != "" {
		allowed = []kind.Surface{s.Surface}
	}
	if err := kind.ValidateSingle("step", s.Members(), allowed); err != nil {
		return err
	}
	return s.validateVersions(declared)
}

func (s Step) Members() []kind.Member {
	return []kind.Member{
		{Name: "key", Set: s.Key != "", Surface: kind.SurfaceShell, Validate: kind.Accept},
		{Name: "type", Set: s.Type != "", Surface: kind.SurfaceShell, Validate: kind.Accept},
		{Name: "click", Set: s.Click != nil, Surface: kind.SurfaceShell, Validate: s.Click.Validate},
		{Name: "right-click", Set: s.RightClick != "", Surface: kind.SurfaceShell, Validate: kind.Accept},
		{Name: "drag", Set: s.Drag != nil, Surface: kind.SurfaceShell, Validate: s.Drag.Validate},
		{Name: "menu", Set: s.Menu != nil, Surface: kind.SurfaceShell, Validate: s.Menu.Validate},
		{Name: "paste", Set: s.Paste != nil, Surface: kind.SurfaceShell, Validate: s.Paste.Validate},
		{Name: "post", Set: s.Post != nil, Surface: kind.SurfaceAPI, Validate: s.Post.Validate},
		{Name: "get", Set: s.Get != nil, Surface: kind.SurfaceAPI, Validate: s.Get.Validate},
		{Name: "get-until", Set: s.GetUntil != nil, Surface: kind.SurfaceAPI, Validate: s.GetUntil.Validate},
		{Name: "cli", Set: s.CLI != nil, Surface: kind.SurfaceCLI, Validate: s.CLI.Validate},
		{Name: "wait-for", Set: s.WaitFor != nil, Validate: s.WaitFor.Validate},
		{Name: "clock.advance", Set: s.ClockAdvance != nil, Validate: s.validateAdvance},
		{Name: "fault", Set: s.Fault != nil, Validate: s.Fault.Validate},
		{Name: "pane.query", Set: s.PaneQuery != nil, Surface: kind.SurfacePane, Validate: s.PaneQuery.Validate},
		{Name: "pane.eval", Set: s.PaneEval != nil, Surface: kind.SurfacePane, Validate: s.PaneEval.Validate},
		{Name: "pane.check", Set: s.PaneCheck != nil, Surface: kind.SurfacePane, Validate: s.PaneCheck.Validate},
		{Name: "shell-wait", Set: s.ShellWait != nil, Surface: kind.SurfaceShell, Validate: s.ShellWait.Validate},
		{Name: "relaunch", Set: s.Relaunch, Surface: kind.SurfaceShell, Validate: kind.Accept},
	}
}

func (s Step) validateAdvance() error {
	if *s.ClockAdvance <= 0 {
		return ErrNonPositiveAdvance
	}
	return nil
}

func (s Step) validateModifiers() error {
	if s.ID != "" {
		if err := kind.ValidateName("step id", s.ID); err != nil {
			return err
		}
	}
	if err := s.validateSurface(); err != nil {
		return err
	}
	if err := s.validateAs(); err != nil {
		return err
	}
	for name, pointer := range s.Capture {
		if err := validateCapture(name, pointer); err != nil {
			return err
		}
	}
	return nil
}

func (s Step) validateSurface() error {
	if s.Surface == "" {
		return nil
	}
	if err := s.Surface.Validate(); err != nil {
		return err
	}
	for _, candidate := range s.Members() {
		mismatched := candidate.Surface != "" && candidate.Surface != s.Surface
		if candidate.Set && mismatched {
			return fmt.Errorf("validate step %s: surface %q: %w", candidate.Name, string(s.Surface), ErrSurfaceMismatch)
		}
	}
	return nil
}

func validateCapture(
	name string,
	pointer string,
) error {
	if err := kind.ValidateName("capture name", name); err != nil {
		return err
	}
	if name == kind.WorkdirName {
		return fmt.Errorf("validate capture %q: %w", name, ErrReservedCapture)
	}
	if !strings.HasPrefix(pointer, kind.PointerPrefix) {
		return fmt.Errorf("validate capture %q: pointer %q: %w", name, pointer, kind.ErrBadPointer)
	}
	return nil
}

func (s Step) Calls() (calls []*invoke.Call) {
	for _, call := range []*invoke.Call{s.Post, s.Get} {
		if call != nil {
			calls = append(calls, call)
		}
	}
	if s.GetUntil != nil {
		calls = append(calls, &s.GetUntil.Call)
	}
	return calls
}

func (s Step) ForVariant(
	variant condition.Variant,
) Step {
	s.Post = invoke.ResolvedCall(s.Post, variant)
	s.Get = invoke.ResolvedCall(s.Get, variant)
	if s.GetUntil != nil {
		until := *s.GetUntil
		until.Expect = until.ExpectFor(variant)
		s.GetUntil = &until
	}
	return s
}

func (s Step) RunsIn(
	variant condition.Variant,
) bool {
	return len(s.OnlyIn) == 0 || slices.Contains(s.OnlyIn, variant)
}
