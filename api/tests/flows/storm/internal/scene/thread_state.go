package scene

type ThreadState struct {
	Working      bool   `json:"working"`
	LiveRunnerID string `json:"liveRunnerId"`
	Title        string `json:"title"`
	TerminalWait *struct {
		Kind    string `json:"kind"`
		Answers []struct {
			ID string `json:"id"`
		} `json:"answers"`
	} `json:"terminalWait"`
}
