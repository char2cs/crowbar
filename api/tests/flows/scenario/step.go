package scenario

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

const pointerPrefix = "/"

var (
	ErrNonPositiveAdvance = errors.New("scenario: clock.advance needs a positive duration")
	ErrSurfaceMismatch    = errors.New("scenario: step surface does not match the step's member")
	ErrBadPointer         = errors.New("scenario: capture needs a JSON pointer starting with a slash")
	ErrReservedCapture    = errors.New("scenario: capture name is reserved")
)

type Step struct {
	ID           string            `yaml:"id"`
	Surface      Surface           `yaml:"surface"`
	Host         string            `yaml:"host"`
	As           StepAs            `yaml:"as"`
	Capture      map[string]string `yaml:"capture"`
	Key          string            `yaml:"key"`
	Type         string            `yaml:"type"`
	Click        *Click            `yaml:"click"`
	RightClick   string            `yaml:"right-click"`
	Drag         *StepDrag         `yaml:"drag"`
	Menu         *StepMenu         `yaml:"menu"`
	Paste        *StepPaste        `yaml:"paste"`
	Post         *Call             `yaml:"post"`
	Get          *Call             `yaml:"get"`
	GetUntil     *GetUntil         `yaml:"get-until"`
	CLI          *CLICall          `yaml:"cli"`
	WaitFor      *WaitFor          `yaml:"wait-for"`
	ClockAdvance *time.Duration    `yaml:"clock.advance"`
	Fault        *Fault            `yaml:"fault"`
	PaneQuery    *PaneQuery        `yaml:"pane.query"`
	PaneEval     *PaneEval         `yaml:"pane.eval"`
	PaneCheck    *PaneCheck        `yaml:"pane.check"`
	ShellWait    *ShellWait        `yaml:"shell-wait"`

	Versions map[daemon.APIVersion]StepVersion `yaml:"versions"`
}

func (s Step) Validate(declared []Surface) error {
	if err := s.validateModifiers(); err != nil {
		return err
	}
	allowed := declared
	if s.Surface != "" {
		allowed = []Surface{s.Surface}
	}
	if err := validateSingle("step", s.members(), allowed); err != nil {
		return err
	}
	return s.validateVersions(declared)
}

func (s Step) members() []member {
	return []member{
		{name: "key", set: s.Key != "", surface: SurfaceShell, validate: accept},
		{name: "type", set: s.Type != "", surface: SurfaceShell, validate: accept},
		{name: "click", set: s.Click != nil, surface: SurfaceShell, validate: s.Click.Validate},
		{name: "right-click", set: s.RightClick != "", surface: SurfaceShell, validate: accept},
		{name: "drag", set: s.Drag != nil, surface: SurfaceShell, validate: s.Drag.Validate},
		{name: "menu", set: s.Menu != nil, surface: SurfaceShell, validate: s.Menu.Validate},
		{name: "paste", set: s.Paste != nil, surface: SurfaceShell, validate: s.Paste.Validate},
		{name: "post", set: s.Post != nil, surface: SurfaceAPI, validate: s.Post.Validate},
		{name: "get", set: s.Get != nil, surface: SurfaceAPI, validate: s.Get.Validate},
		{name: "get-until", set: s.GetUntil != nil, surface: SurfaceAPI, validate: s.GetUntil.Validate},
		{name: "cli", set: s.CLI != nil, surface: SurfaceCLI, validate: s.CLI.Validate},
		{name: "wait-for", set: s.WaitFor != nil, validate: s.WaitFor.Validate},
		{name: "clock.advance", set: s.ClockAdvance != nil, validate: s.validateAdvance},
		{name: "fault", set: s.Fault != nil, validate: s.Fault.Validate},
		{name: "pane.query", set: s.PaneQuery != nil, surface: SurfacePane, validate: s.PaneQuery.Validate},
		{name: "pane.eval", set: s.PaneEval != nil, surface: SurfacePane, validate: s.PaneEval.Validate},
		{name: "pane.check", set: s.PaneCheck != nil, surface: SurfacePane, validate: s.PaneCheck.Validate},
		{name: "shell-wait", set: s.ShellWait != nil, surface: SurfaceShell, validate: s.ShellWait.Validate},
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
		if err := validateName("step id", s.ID); err != nil {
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
	for _, candidate := range s.members() {
		mismatched := candidate.surface != "" && candidate.surface != s.Surface
		if candidate.set && mismatched {
			return fmt.Errorf("validate step %s: surface %q: %w", candidate.name, string(s.Surface), ErrSurfaceMismatch)
		}
	}
	return nil
}

func validateCapture(
	name string,
	pointer string,
) error {
	if err := validateName("capture name", name); err != nil {
		return err
	}
	if name == workdirName {
		return fmt.Errorf("validate capture %q: %w", name, ErrReservedCapture)
	}
	if !strings.HasPrefix(pointer, pointerPrefix) {
		return fmt.Errorf("validate capture %q: pointer %q: %w", name, pointer, ErrBadPointer)
	}
	return nil
}
