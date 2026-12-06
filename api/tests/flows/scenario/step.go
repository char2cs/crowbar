package scenario

import (
	"errors"
	"time"
)

var ErrNonPositiveAdvance = errors.New("scenario: clock.advance needs a positive duration")

type Step struct {
	Key          string         `yaml:"key"`
	Type         string         `yaml:"type"`
	Post         *Call          `yaml:"post"`
	Get          *Call          `yaml:"get"`
	CLI          *CLICall       `yaml:"cli"`
	WaitFor      *WaitFor       `yaml:"wait-for"`
	ClockAdvance *time.Duration `yaml:"clock.advance"`
	Fault        *Fault         `yaml:"fault"`
	PaneQuery    *PaneQuery     `yaml:"pane.query"`
	PaneEval     *PaneEval      `yaml:"pane.eval"`
}

func (s Step) Validate(declared []Surface) error {
	return validateSingle("step", s.members(), declared)
}

func (s Step) members() []member {
	return []member{
		{name: "key", set: s.Key != "", surface: SurfaceShell, validate: accept},
		{name: "type", set: s.Type != "", surface: SurfaceShell, validate: accept},
		{name: "post", set: s.Post != nil, surface: SurfaceAPI, validate: s.Post.Validate},
		{name: "get", set: s.Get != nil, surface: SurfaceAPI, validate: s.Get.Validate},
		{name: "cli", set: s.CLI != nil, surface: SurfaceCLI, validate: s.CLI.Validate},
		{name: "wait-for", set: s.WaitFor != nil, validate: s.WaitFor.Validate},
		{name: "clock.advance", set: s.ClockAdvance != nil, validate: s.validateAdvance},
		{name: "fault", set: s.Fault != nil, validate: s.Fault.Validate},
		{name: "pane.query", set: s.PaneQuery != nil, surface: SurfacePane, validate: s.PaneQuery.Validate},
		{name: "pane.eval", set: s.PaneEval != nil, surface: SurfacePane, validate: s.PaneEval.Validate},
	}
}

func (s Step) validateAdvance() error {
	if *s.ClockAdvance <= 0 {
		return ErrNonPositiveAdvance
	}
	return nil
}
