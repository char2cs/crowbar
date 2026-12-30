package shell

type Body struct {
	Phase      string `json:"phase"`
	ShellID    string `json:"shellId"`
	Kind       string `json:"kind,omitempty"`
	Command    string `json:"command,omitempty"`
	Label      string `json:"label,omitempty"`
	Cwd        string `json:"cwd,omitempty"`
	Ref        string `json:"ref,omitempty"`
	Persistent bool   `json:"persistent,omitempty"`
	TimeoutMS  int    `json:"timeoutMs,omitempty"`
	Status     string `json:"status,omitempty"`
	ExitCode   *int   `json:"exitCode,omitempty"`
	Tail       string `json:"tail,omitempty"`
	Summary    string `json:"summary,omitempty"`
	Cause      string `json:"cause,omitempty"`
}
