package manifest

import (
	"strings"
)

const (
	uiSuffix       = "/"
	reasonWorld    = "must be %s@<major>.<minor>.<patch>"
	reasonOldWorld = "is older than the supported world"
	reasonUIDir    = "must be a directory path ending in /"
)

func validateWorld(parsed Manifest) error {
	declared, ok := worldVersion(parsed.World)
	if !ok {
		return rejectf(keyWorld, reasonWorld, WorldName)
	}
	if compareVersions(declared, supportedWorld()) < 0 {
		return reject(keyWorld, reasonOldWorld)
	}
	if err := requireFile(parsed, keyWasm, parsed.Wasm); err != nil {
		return err
	}
	return validateUIDirectory(parsed.UI)
}

func validateUIDirectory(directory string) error {
	if directory == "" {
		return nil
	}
	trimmed, found := strings.CutSuffix(directory, uiSuffix)
	if !found || !isSafePath(trimmed) {
		return reject(keyUI, reasonUIDir)
	}
	return nil
}
