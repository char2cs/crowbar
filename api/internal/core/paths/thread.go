package paths

import "path/filepath"

const (
	threadsDirName     = "threads"
	attachmentsDirName = "attachments"
	relayDirName       = "relay"
	terminalDirName    = "terminal"
	runnersDirName     = "runners"
	runnerSeparator    = "-"
)

func ThreadDir(
	crowbarHome string,
	threadID string,
) string {
	return filepath.Join(crowbarHome, threadsDirName, threadID)
}

func AttachmentsDir(
	crowbarHome string,
	threadID string,
) string {
	return filepath.Join(ThreadDir(crowbarHome, threadID), attachmentsDirName)
}

func RelayDir(
	crowbarHome string,
	threadID string,
) string {
	return filepath.Join(ThreadDir(crowbarHome, threadID), relayDirName)
}

func TerminalDir(
	crowbarHome string,
	threadID string,
) string {
	return filepath.Join(ThreadDir(crowbarHome, threadID), terminalDirName)
}

func RunnerDir(
	crowbarHome string,
	threadID string,
	runnerID string,
	provider string,
) string {
	return filepath.Join(
		ThreadDir(crowbarHome, threadID),
		runnersDirName,
		runnerID+runnerSeparator+provider,
	)
}
