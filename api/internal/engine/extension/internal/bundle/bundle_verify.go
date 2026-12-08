package bundle

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"slices"
)

const (
	reasonNotInFiles = "file is not listed in files"
	reasonMissing    = "listed in files but missing from the package"
	reasonChanged    = "sha256 differs from files"
	reasonNoWasm     = "the component is not listed in files"
	reasonVersion    = "version %q is not usable as a directory name"
)

func verify(
	spec UnpackSpec,
	archive map[string][]byte,
) error {
	for _, name := range slices.Sorted(maps.Keys(archive)) {
		if _, listed := spec.Files[name]; !listed && name != manifestName {
			return reject(name, reasonNotInFiles)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(spec.Files)) {
		if err := verifyFile(name, spec.Files[name], archive); err != nil {
			return err
		}
	}
	if _, listed := spec.Files[spec.Wasm]; !listed {
		return reject(spec.Wasm, reasonNoWasm)
	}
	if !usableSegment(spec.Version) {
		return rejectf(spec.ID, reasonVersion, spec.Version)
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
		return reject(name, reasonMissing)
	}
	sum := sha256.Sum256(content)
	if hex.EncodeToString(sum[:]) != digest {
		return reject(name, reasonChanged)
	}
	return nil
}
