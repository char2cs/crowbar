package template

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/mcpspec"

type Values struct {
	Tmp string
	ID  string

	Message string

	Context string

	ContextPointer string

	ChatID string

	GapTurns string

	Model  string
	Effort string

	Cwd        string
	CrowbarBin string
	Segid      string

	RunnerToken string

	RelayID  string
	RelayDir string

	HookBase string

	Provider  string
	ProjectID string

	CrowbarHome string

	AttachmentsDir string

	DaemonHost string

	Session string

	PermissionVars  map[string]string
	ModelParts      map[string]string
	PermissionLevel string

	Tools mcpspec.Injection
}
