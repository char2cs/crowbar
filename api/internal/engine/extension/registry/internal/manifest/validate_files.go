package manifest

import (
	"maps"
	"path"
	"slices"
	"strings"
)

const (
	Filename          = "crowbar.extension.yaml"
	parentSegment     = ".."
	reasonSafePath    = "must be a relative path inside the package"
	reasonDigest      = "must be a lowercase hex sha256"
	reasonNotListed   = "%s is not listed in files"
	reasonManifestRef = "the manifest cannot list itself"
	reasonNoUI        = "needs ui: to be declared"
	reasonEntryUnder  = "%s is outside ui: %s"
	entrySeparator    = "#"
)

func validateFiles(parsed Manifest) error {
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
	key := member(keyFiles, name)
	if name == Filename {
		return reject(key, reasonManifestRef)
	}
	if !isSafePath(name) {
		return reject(key, reasonSafePath)
	}
	if !isDigest(digest) {
		return reject(key, reasonDigest)
	}
	return nil
}

func isSafePath(name string) bool {
	clean := path.Clean(name) == name
	escapes := name == parentSegment || strings.HasPrefix(name, parentSegment+"/")
	return name != "" && clean && !escapes && !path.IsAbs(name) && !strings.Contains(name, "\\")
}

func requireFile(
	parsed Manifest,
	key string,
	name string,
) error {
	if _, listed := parsed.Files[name]; !listed {
		return rejectf(key, reasonNotListed, name)
	}
	return nil
}

func requireEntry(
	parsed Manifest,
	key string,
	entry string,
) error {
	if parsed.UI == "" {
		return reject(key, reasonNoUI)
	}
	name, _, _ := strings.Cut(entry, entrySeparator)
	if !strings.HasPrefix(name, parsed.UI) {
		return rejectf(key, reasonEntryUnder, name, parsed.UI)
	}
	return requireFile(parsed, key, name)
}
