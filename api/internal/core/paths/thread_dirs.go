package paths

type ThreadDirs struct {
	attachments func(crowbarHome, threadID string) string
	relay       func(crowbarHome, threadID string) string
	runner      func(crowbarHome, threadID, runnerID, provider string) string
}

func NewThreadDirs() ThreadDirs {
	return ThreadDirs{
		attachments: AttachmentsDir,
		relay:       RelayDir,
		runner:      RunnerDir,
	}
}

func (d ThreadDirs) AttachmentsDir(
	crowbarHome string,
	threadID string,
) string {
	return d.attachments(crowbarHome, threadID)
}

func (d ThreadDirs) RelayDir(
	crowbarHome string,
	threadID string,
) string {
	return d.relay(crowbarHome, threadID)
}

func (d ThreadDirs) RunnerDir(
	crowbarHome string,
	threadID string,
	runnerID string,
	provider string,
) string {
	return d.runner(crowbarHome, threadID, runnerID, provider)
}
