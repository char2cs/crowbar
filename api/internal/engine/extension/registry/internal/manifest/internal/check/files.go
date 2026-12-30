package check

import (
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const (
	ParentSegment     = ".."
	SchemaSuffix      = ".schema.json"
	reasonSafePath    = "must be a relative path inside the package"
	reasonDigest      = "must be a lowercase hex sha256"
	reasonNotListed   = "%s is not listed in files"
	reasonManifestRef = "the manifest cannot list itself"
	reasonNoUI        = "needs ui: to be declared"
	reasonEntryUnder  = "%s is outside ui: %s"
	entrySeparator    = "#"
	drawingSuffix     = ".svg"
)

func Files(listing Listing) error {
	for _, name := range slices.Sorted(maps.Keys(listing.Files)) {
		if err := validateListedFile(name, listing.Files[name]); err != nil {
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
	if name == Name {
		return refuse.Reject(key, reasonManifestRef)
	}
	if !IsSafePath(name) {
		return refuse.Reject(key, reasonSafePath)
	}
	if !IsDigest(digest) {
		return refuse.Reject(key, reasonDigest)
	}
	return nil
}

func IsSafePath(name string) bool {
	clean := path.Clean(name) == name
	escapes := name == ParentSegment || strings.HasPrefix(name, ParentSegment+"/")
	return name != "" && clean && !escapes && !path.IsAbs(name) && !strings.Contains(name, "\\")
}
