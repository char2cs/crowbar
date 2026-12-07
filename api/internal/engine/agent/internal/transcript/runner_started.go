package transcript

type RunnerStarted struct {
	RunnerID              string `json:"runnerId"`
	Provider              string `json:"provider"`
	TerminalSession       string `json:"terminalSession"`
	LaunchModel           string `json:"launchModel"`
	LaunchEffort          string `json:"launchEffort"`
	LaunchPermissionLevel string `json:"launchPermissionLevel"`
	ResumeSessionID       string `json:"resumeSessionId"`
}
