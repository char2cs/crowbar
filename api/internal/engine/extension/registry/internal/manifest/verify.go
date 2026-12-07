package manifest

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	reasonNotInFiles = "file is not listed in files"
	reasonMissing    = "listed in files but missing from the package"
	reasonChanged    = "sha256 differs from files"
	reasonSchemaJSON = "schema is not valid JSON"
	reasonSchemaSize = "schema is larger than %d bytes"
)

func Verify(
	parsed Manifest,
	archive map[string][]byte,
) error {
	for _, name := range slices.Sorted(maps.Keys(archive)) {
		_, listed := parsed.Files[name]
		if !listed && name != Filename {
			return reject(name, reasonNotInFiles)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(parsed.Files)) {
		if err := verifyFile(name, parsed.Files[name], archive); err != nil {
			return err
		}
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
	if !strings.HasSuffix(name, schemaSuffix) {
		return nil
	}
	return verifySchema(name, content)
}

func verifySchema(
	name string,
	content []byte,
) error {
	if !json.Valid(content) {
		return reject(name, reasonSchemaJSON)
	}
	if strings.HasPrefix(name, toolsDir) && len(content) > model.MaxToolSchema {
		return rejectf(name, reasonSchemaSize, model.MaxToolSchema)
	}
	return nil
}
