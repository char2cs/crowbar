package file

import (
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/charset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const (
	Filename          = "crowbar.extension.yaml"
	ParentSegment     = ".."
	SchemaSuffix      = ".schema.json"
	reasonSafePath    = "must be a relative path inside the package"
	reasonDigest      = "must be a lowercase hex sha256"
	reasonNotListed   = "%s is not listed in files"
	reasonManifestRef = "the manifest cannot list itself"
	reasonNoUI        = "needs ui: to be declared"
	reasonEntryUnder  = "%s is outside ui: %s"
	entrySeparator    = "#"
)

func Check(parsed document.Manifest) error {
	for _, name := range slices.Sorted(maps.Keys(parsed.Files)) {
		if err := validateListedFile(name, parsed.Files[name]); err != nil {
			return err
		}
	}
	return nil
}

func validateListedFile(
	name string,
	digest string,
) error {
	key := refuse.Member(refuse.KeyFiles, name)
	if name == Filename {
		return refuse.Reject(key, reasonManifestRef)
	}
	if !IsSafePath(name) {
		return refuse.Reject(key, reasonSafePath)
	}
	if !charset.IsDigest(digest) {
		return refuse.Reject(key, reasonDigest)
	}
	return nil
}

func IsSafePath(name string) bool {
	clean := path.Clean(name) == name
	escapes := name == ParentSegment || strings.HasPrefix(name, ParentSegment+"/")
	return name != "" && clean && !escapes && !path.IsAbs(name) && !strings.Contains(name, "\\")
}

func RequireFile(
	parsed document.Manifest,
	key string,
	name string,
) error {
	if _, listed := parsed.Files[name]; !listed {
		return refuse.Rejectf(key, reasonNotListed, name)
	}
	return nil
}

func RequireEntry(
	parsed document.Manifest,
	key string,
	entry string,
) error {
	if parsed.UI == "" {
		return refuse.Reject(key, reasonNoUI)
	}
	name, _, _ := strings.Cut(entry, entrySeparator)
	if !strings.HasPrefix(name, parsed.UI) {
		return refuse.Rejectf(key, reasonEntryUnder, name, parsed.UI)
	}
	return RequireFile(parsed, key, name)
}
