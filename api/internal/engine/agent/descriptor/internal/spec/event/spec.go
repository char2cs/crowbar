package event

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/task"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

type Spec struct {
	In               wire.Ref                    `yaml:"in"`
	Out              wire.Ref                    `yaml:"out"`
	Ask              wire.Ref                    `yaml:"ask"`
	Transport        string                      `yaml:"transport"`
	Surfaces         []string                    `yaml:"surfaces"`
	When             wire.WhenMap                `yaml:"when"`
	Also             bool                        `yaml:"also"`
	EndsAtAction     bool                        `yaml:"ends_at_action"`
	OpensTurn        bool                        `yaml:"opens_turn"`
	OwesTurn         bool                        `yaml:"owes_turn"`
	PaysTurn         bool                        `yaml:"pays_turn"`
	Map              wire.FieldMap               `yaml:"map"`
	Required         []string                    `yaml:"required"`
	Fixtures         []string                    `yaml:"fixtures"`
	Unverified       bool                        `yaml:"unverified"`
	UnverifiedFields []string                    `yaml:"unverified_fields"`
	API              *wire.ChannelBlock          `yaml:"api"`
	Hooks            *wire.ChannelBlock          `yaml:"hooks"`
	Send             map[string]any              `yaml:"send"`
	Reply            map[string]string           `yaml:"reply"`
	ReplyRequest     string                      `yaml:"reply_request"`
	Answerable       *bool                       `yaml:"answerable"`
	TimeoutSeconds   int                         `yaml:"timeout_seconds"`
	RateLimits       []RateLimitSpec             `yaml:"rate_limits"`
	AnswersInto      string                      `yaml:"answers_into"`
	ToolSuggestions  map[string][]map[string]any `yaml:"tool_suggestions"`
	Steps            *payload.StepsSpec          `yaml:"steps"`
	StatusMap        map[string]string           `yaml:"status_map"`
	KindMap          map[string]string           `yaml:"kind_map"`
	ShellKindMap     map[string]string           `yaml:"shell_kind_map"`
	Locations        *payload.LocationsSpec      `yaml:"locations"`
	DiffFiles        *payload.DiffFilesSpec      `yaml:"diff_files"`
	Patch            *payload.PatchSpec          `yaml:"patch"`
	RunningTasks     *task.RunningTasksSpec      `yaml:"running_tasks"`
	Fresh            []payload.CallStep          `yaml:"fresh"`
	Resume           []payload.CallStep          `yaml:"resume"`
	Action           []payload.CallStep          `yaml:"action"`
}

func (e Spec) WireEvent() (
	wire.Ref,
	string,
) {
	if !e.In.Empty() {
		return e.In, wire.DirectionIn
	}
	if !e.Out.Empty() {
		return e.Out, wire.DirectionOut
	}
	if !e.Ask.Empty() {
		return e.Ask, wire.DirectionAsk
	}
	return nil, ""
}
