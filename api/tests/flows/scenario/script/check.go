package script

import (
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/inspect"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

var ErrHostWithoutCall = errors.New("scenario: a check names a host but calls nothing on it")

type Check struct {
	Host    string              `yaml:"host"`
	OnlyIn  []condition.Variant `yaml:"only-in"`
	Get     *invoke.Call        `yaml:"get"`
	Stream  string              `yaml:"stream"`
	WaitFor *invoke.WaitFor     `yaml:"wait-for"`
	File    *invoke.FileCheck   `yaml:"file"`
	CLI     *invoke.CLICall     `yaml:"cli"`
	Pane    *inspect.PaneQuery  `yaml:"pane.query"`
	PaneAt  *inspect.PaneCheck  `yaml:"pane.check"`
	Shell   *gesture.ShellCheck `yaml:"shell"`
}

func (c Check) Validate(declared []kind.Surface) error {
	calls := c.Get != nil || c.CLI != nil
	if c.Host != "" && !calls {
		return fmt.Errorf("validate then: host %q: %w", c.Host, ErrHostWithoutCall)
	}
	return kind.ValidateSingle("then", c.members(), declared)
}

func (c Check) members() []kind.Member {
	return []kind.Member{
		{Name: "get", Set: c.Get != nil, Surface: kind.SurfaceAPI, Validate: c.Get.Validate},
		{Name: "stream", Set: c.Stream != "", Validate: kind.Accept},
		{Name: "wait-for", Set: c.WaitFor != nil, Validate: c.WaitFor.Validate},
		{Name: "file", Set: c.File != nil, Validate: c.File.Validate},
		{Name: "cli", Set: c.CLI != nil, Surface: kind.SurfaceCLI, Validate: c.CLI.Validate},
		{Name: "pane.query", Set: c.Pane != nil, Surface: kind.SurfacePane, Validate: c.Pane.Validate},
		{Name: "pane.check", Set: c.PaneAt != nil, Surface: kind.SurfacePane, Validate: c.PaneAt.Validate},
		{Name: "shell", Set: c.Shell != nil, Surface: kind.SurfaceShell, Validate: c.Shell.Validate},
	}
}

func (c Check) RunsIn(
	variant condition.Variant,
) bool {
	return len(c.OnlyIn) == 0 || slices.Contains(c.OnlyIn, variant)
}

func (c Check) AppliesTo(
	surface kind.Surface,
) bool {
	headless := surface == kind.SurfaceAPI || surface == kind.SurfaceCLI
	needsUI := c.Shell != nil || c.Pane != nil || c.PaneAt != nil
	return !headless || !needsUI
}
