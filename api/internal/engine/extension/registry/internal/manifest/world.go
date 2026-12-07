package manifest

import (
	"strings"
)

const (
	SupportedManifest = 1
	WorldName         = "crowbar:extension/extension"
	worldSeparator    = "@"
	supportedMajor    = 1
)

func supportedWorld() version {
	return version{major: supportedMajor}
}

func worldVersion(world string) (
	declared version,
	ok bool,
) {
	name, text, found := strings.Cut(world, worldSeparator)
	if !found || name != WorldName {
		return version{}, false
	}
	return parseVersion(text)
}
