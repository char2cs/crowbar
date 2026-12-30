package world

import (
	"strings"
)

const (
	SupportedManifest = 2
	Name              = "crowbar:extension/extension"
	Separator         = "@"
	supportedMajor    = 1
	supportedMinor    = 1
	reasonEarlier     = "this extension was built for an earlier Crowbar; install a newer version of it"
)

func Supported() Version {
	return Version{major: supportedMajor, minor: supportedMinor}
}

func Declared(world string) (
	declared Version,
	ok bool,
) {
	name, text, found := strings.Cut(world, Separator)
	if !found || name != Name {
		return Version{}, false
	}
	return ParseVersion(text)
}
