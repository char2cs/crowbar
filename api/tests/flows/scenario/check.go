package scenario

type Check struct {
	Get    *Call       `yaml:"get"`
	Stream string      `yaml:"stream"`
	File   *FileCheck  `yaml:"file"`
	CLI    *CLICall    `yaml:"cli"`
	Pane   *PaneQuery  `yaml:"pane.query"`
	PaneAt *PaneCheck  `yaml:"pane.check"`
	Shell  *ShellCheck `yaml:"shell"`
}

func (c Check) Validate(declared []Surface) error {
	return validateSingle("then", c.members(), declared)
}

func (c Check) members() []member {
	return []member{
		{name: "get", set: c.Get != nil, surface: SurfaceAPI, validate: c.Get.Validate},
		{name: "stream", set: c.Stream != "", validate: accept},
		{name: "file", set: c.File != nil, validate: c.File.Validate},
		{name: "cli", set: c.CLI != nil, surface: SurfaceCLI, validate: c.CLI.Validate},
		{name: "pane.query", set: c.Pane != nil, surface: SurfacePane, validate: c.Pane.Validate},
		{name: "pane.check", set: c.PaneAt != nil, surface: SurfacePane, validate: c.PaneAt.Validate},
		{name: "shell", set: c.Shell != nil, surface: SurfaceShell, validate: c.Shell.Validate},
	}
}
