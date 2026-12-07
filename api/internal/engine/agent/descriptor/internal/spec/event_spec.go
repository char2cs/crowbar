package spec

type EventSpec struct {
	In               WireRef                     `yaml:"in"`
	Out              WireRef                     `yaml:"out"`
	Ask              WireRef                     `yaml:"ask"`
	Transport        string                      `yaml:"transport"`
	Surfaces         []string                    `yaml:"surfaces"`
	When             WhenMap                     `yaml:"when"`
	Also             bool                        `yaml:"also"`
	EndsAtAction     bool                        `yaml:"ends_at_action"`
	OpensTurn        bool                        `yaml:"opens_turn"`
	Map              FieldMap                    `yaml:"map"`
	Required         []string                    `yaml:"required"`
	Fixtures         []string                    `yaml:"fixtures"`
	Unverified       bool                        `yaml:"unverified"`
	UnverifiedFields []string                    `yaml:"unverified_fields"`
	API              *ChannelBlock               `yaml:"api"`
	Hooks            *ChannelBlock               `yaml:"hooks"`
	Send             map[string]any              `yaml:"send"`
	Reply            map[string]string           `yaml:"reply"`
	ReplyRequest     string                      `yaml:"reply_request"`
	Answerable       *bool                       `yaml:"answerable"`
	TimeoutSeconds   int                         `yaml:"timeout_seconds"`
	RateLimits       []RateLimitSpec             `yaml:"rate_limits"`
	AnswersInto      string                      `yaml:"answers_into"`
	ToolSuggestions  map[string][]map[string]any `yaml:"tool_suggestions"`
	Steps            *StepsSpec                  `yaml:"steps"`
	StatusMap        map[string]string           `yaml:"status_map"`
	KindMap          map[string]string           `yaml:"kind_map"`
	ShellKindMap     map[string]string           `yaml:"shell_kind_map"`
	Locations        *LocationsSpec              `yaml:"locations"`
	DiffFiles        *DiffFilesSpec              `yaml:"diff_files"`
	Patch            *PatchSpec                  `yaml:"patch"`
	RunningTasks     *RunningTasksSpec           `yaml:"running_tasks"`
	Fresh            []CallStep                  `yaml:"fresh"`
	Resume           []CallStep                  `yaml:"resume"`
	Action           []CallStep                  `yaml:"action"`
}

func (e EventSpec) WireEvent() (
	WireRef,
	string,
) {
	if !e.In.Empty() {
		return e.In, directionIn
	}
	if !e.Out.Empty() {
		return e.Out, directionOut
	}
	if !e.Ask.Empty() {
		return e.Ask, directionAsk
	}
	return nil, ""
}
