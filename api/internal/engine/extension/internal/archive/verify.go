package archive

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/version"
)

const (
	reasonNotInFiles = "file is not listed in files"
	reasonMissing    = "listed in files but missing from the package"
	reasonChanged    = "sha256 differs from files"
	reasonNoWasm     = "the component is not listed in files"
	reasonVersion    = "version %q is not usable as a directory name"
)

func Verify(
	spec unpack.Spec,
	archive map[string][]byte,
) error {
	return verify(spec, archive, verifyFile)
}

func VerifyListing(
	spec unpack.Spec,
	members map[string][]byte,
) error {
	return verify(spec, members, requireMember)
}

func verify(
	spec unpack.Spec,
	archive map[string][]byte,
	check func(name string, digest string, archive map[string][]byte) error,
) error {
	for _, name := range slices.Sorted(maps.Keys(archive)) {
		if _, listed := spec.Files[name]; !listed && name != layout.ManifestName {
			return Reject(name, reasonNotInFiles)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(spec.Files)) {
		if err := check(name, spec.Files[name], archive); err != nil {
			return err
		}
	}
	if _, listed := spec.Files[spec.Wasm]; !listed {
		return Reject(spec.Wasm, reasonNoWasm)
	}
	if !version.UsableSegment(spec.Version) {
		return Rejectf(spec.ID, reasonVersion, spec.Version)
	}
	return nil
}

func requireMember(
	name string,
	_ string,
	members map[string][]byte,
) error {
	if _, present := members[name]; !present {
		return Reject(name, reasonMissing)
	}
	return nil
}

func verifyFile(
	name string,
	digest string,
	archive map[string][]byte,
) error {
	content, present := archive[name]
	if !present {
		return Reject(name, reasonMissing)
	}
	sum := sha256.Sum256(content)
	if hex.EncodeToString(sum[:]) != digest {
		return Reject(name, reasonChanged)
	}
	return nil
}
