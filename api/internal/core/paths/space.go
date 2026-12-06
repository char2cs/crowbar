package paths

import "path/filepath"

const (
	spacesDirName    = "spaces"
	terminalsDirName = "terminals"
)

func SpaceExtensionDir(
	crowbarHome string,
	spaceID string,
	extensionID string,
) string {
	return filepath.Join(crowbarHome, spacesDirName, spaceID, extensionID)
}

func SpaceTerminalsDir(
	crowbarHome string,
	spaceID string,
) string {
	return filepath.Join(crowbarHome, spacesDirName, spaceID, terminalsDirName)
}
