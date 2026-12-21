package identity

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/world"
)

const (
	uiSuffix       = "/"
	reasonWorld    = "must be %s@<major>.<minor>.<patch>"
	reasonOldWorld = "is older than the supported world"
	reasonUIDir    = "must be a directory path ending in /"
)

func CheckWorld(parsed document.Manifest) error {
	declared, ok := world.Declared(parsed.World)
	if !ok {
		return refuse.Rejectf(refuse.KeyWorld, reasonWorld, world.WorldName)
	}
	if world.Compare(declared, world.Supported()) < 0 {
		return refuse.Reject(refuse.KeyWorld, reasonOldWorld)
	}
	if err := check.RequireFile(parsed, refuse.KeyWasm, parsed.Wasm); err != nil {
		return err
	}
	return validateUIDirectory(parsed.UI)
}

func validateUIDirectory(directory string) error {
	if directory == "" {
		return nil
	}
	trimmed, found := strings.CutSuffix(directory, uiSuffix)
	if !found || !check.IsSafePath(trimmed) {
		return refuse.Reject(refuse.KeyUI, reasonUIDir)
	}
	return nil
}
