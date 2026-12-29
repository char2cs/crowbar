package providerview

import (
	"github.com/char2cs/crowbar/api/internal/domain/agent"
)

type View struct {
	ID                  string              `json:"id"`
	DisplayName         string              `json:"displayName"`
	Icon                string              `json:"icon"`
	Custom              bool                `json:"custom"`
	Connected           bool                `json:"connected"`
	Enabled             bool                `json:"enabled"`
	MCPEnabled          bool                `json:"mcpEnabled"`
	MCPSupported        bool                `json:"mcpSupported"`
	Compaction          bool                `json:"compaction"`
	ShellStop           bool                `json:"shellStop"`
	Hotswap             bool                `json:"hotswap"`
	SignIn              string              `json:"signIn,omitempty"`
	PromptAcceptsDuring []string            `json:"promptAcceptsDuring,omitempty"`
	HasTerminal         bool                `json:"hasTerminal"`
	TerminalStartHere   bool                `json:"terminalStartHere"`
	ModelSelect         bool                `json:"modelSelect"`
	EffortSelect        bool                `json:"effortSelect"`
	ActivityEvents      []string            `json:"activityEvents,omitempty"`
	Models              []string            `json:"models,omitempty"`
	DefaultModel        string              `json:"defaultModel,omitempty"`
	Efforts             map[string][]string `json:"efforts,omitempty"`
	DefaultEfforts      map[string]string   `json:"defaultEfforts,omitempty"`
	PermissionLevels    []string            `json:"permissionLevels,omitempty"`
}

func ViewOf(
	source agent.Provider,
) View {
	return View{
		ID:                  source.ID,
		DisplayName:         source.DisplayName,
		Icon:                source.Icon,
		Custom:              source.Custom,
		Connected:           source.Connected,
		Enabled:             source.Enabled,
		MCPEnabled:          source.MCPEnabled,
		MCPSupported:        source.MCPSupported,
		Compaction:          source.Compaction,
		ShellStop:           source.ShellStop,
		Hotswap:             source.Hotswap,
		SignIn:              source.SignIn,
		PromptAcceptsDuring: source.PromptAcceptsDuring,
		HasTerminal:         source.HasTerminal,
		TerminalStartHere:   source.TerminalStartHere,
		ModelSelect:         source.ModelSelect,
		EffortSelect:        source.EffortSelect,
		ActivityEvents:      source.ActivityEvents,
		Models:              source.Models,
		DefaultModel:        source.DefaultModel,
		Efforts:             source.Efforts,
		DefaultEfforts:      source.DefaultEfforts,
		PermissionLevels:    source.PermissionLevels,
	}
}
