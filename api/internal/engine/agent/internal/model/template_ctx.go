package model

type TemplateCtx struct {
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

	RelayID    string
	RelayDir   string
	RelayToken string

	HookBase string

	Provider    string
	ProjectID   string
	RepoID      string
	WorkspaceID string

	CrowbarHome string

	AttachmentsDir string

	DaemonHost string

	Session string

	PermissionVars  map[string]string
	ModelParts      map[string]string
	PermissionLevel string
}
