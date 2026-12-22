package runner

type Exited struct {
	RunnerID string `json:"runnerId"`
	Reason   string `json:"reason"`
	ExitCode int    `json:"exitCode"`
	Detail   string `json:"detail,omitempty"`
}
