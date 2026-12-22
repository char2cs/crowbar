package identity

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/world"
)

const (
	uiSuffix       = "/"
	reasonWorld    = "must be %s@<major>.<minor>.<patch>"
	reasonOldWorld = "is older than the supported world"
	reasonUIDir    = "must be a directory path ending in /"
)

func CheckWorld(
	declaredWorld string,
	wasm string,
	listing check.Listing,
) error {
	declared, ok := world.Declared(declaredWorld)
	if !ok {
		return refuse.Rejectf(refuse.KeyWorld, reasonWorld, world.Name)
	}
	if world.Compare(declared, world.Supported()) < 0 {
		return refuse.Reject(refuse.KeyWorld, reasonOldWorld)
	}
	if err := check.RequireFile(listing, refuse.KeyWasm, wasm); err != nil {
		return err
	}
	return validateUIDirectory(listing.UI)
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
